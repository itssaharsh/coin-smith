package builder

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"sort"

	"coinsmith/internal/types"

	"github.com/btcsuite/btcd/btcutil/psbt"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/chaincfg/chainhash"
	"github.com/btcsuite/btcd/wire"
)

const (
	DustThreshold      = 546
	HighFeeSats        = 1_000_000
	HighFeeRateSatVB   = 200.0
	LocktimeBoundary   = 500_000_000
	SequenceFinal      = 0xFFFFFFFF
	SequenceRBF        = 0xFFFFFFFD
	SequenceLocktime   = 0xFFFFFFFE
)

// Builder handles PSBT transaction building
type Builder struct {
	fixture *types.Fixture
	network *chaincfg.Params
}

// NewBuilder creates a new Builder
func NewBuilder(fixture *types.Fixture) (*Builder, error) {
	if fixture == nil {
		return nil, errors.New("fixture is nil")
	}

	// Validate fixture
	if err := validateFixture(fixture); err != nil {
		return nil, err
	}

	// Determine network
	var network *chaincfg.Params
	switch fixture.Network {
	case "mainnet":
		network = &chaincfg.MainNetParams
	case "testnet":
		network = &chaincfg.TestNet3Params
	case "regtest":
		network = &chaincfg.RegressionNetParams
	default:
		return nil, fmt.Errorf("unsupported network: %s", fixture.Network)
	}

	return &Builder{
		fixture: fixture,
		network: network,
	}, nil
}

// Build constructs the PSBT and returns the result
func (b *Builder) Build() (*types.BuildResult, error) {
	// Calculate total payment amount
	totalPayment := uint64(0)
	for _, payment := range b.fixture.Payments {
		totalPayment += payment.ValueSats
	}

	// Select coins (greedy strategy: sort by value descending)
	selectedInputs, err := b.selectCoins(totalPayment)
	if err != nil {
		return nil, err
	}

	// Calculate available amount
	totalInput := uint64(0)
	for _, utxo := range selectedInputs {
		totalInput += utxo.ValueSats
	}

	// Determine nLockTime and nSequence
	locktime, sequence := b.calculateLocktimeAndSequence()

	// Build the transaction iteratively (change affects size affects fee affects change)
	outputs, changeIndex, feeSats, vbytes, err := b.buildOutputs(
		selectedInputs, totalPayment, totalInput, sequence,
	)
	if err != nil {
		return nil, err
	}

	// Calculate actual fee rate
	feeRate := float64(feeSats) / float64(vbytes)

	// Build PSBT
	psbtBase64, err := b.buildPSBT(selectedInputs, outputs, locktime, sequence)
	if err != nil {
		return nil, err
	}

	// Generate warnings
	warnings := b.generateWarnings(feeSats, feeRate, outputs, changeIndex, sequence)

	// Determine locktime type
	locktimeType := b.getLocktimeType(locktime)

	return &types.BuildResult{
		SelectedInputs: selectedInputs,
		Outputs:        outputs,
		ChangeIndex:    changeIndex,
		FeeSats:        feeSats,
		FeeRateSatVB:   feeRate,
		VBytes:         vbytes,
		Locktime:       locktime,
		LocktimeType:   locktimeType,
		RBFSignaling:   sequence <= SequenceRBF,
		PSBTBase64:     psbtBase64,
		Warnings:       warnings,
	}, nil
}

// selectCoins selects UTXOs using a greedy strategy
func (b *Builder) selectCoins(targetAmount uint64) ([]types.UTXO, error) {
	// Sort UTXOs by value descending
	sortedUTXOs := make([]types.UTXO, len(b.fixture.UTXOs))
	copy(sortedUTXOs, b.fixture.UTXOs)
	sort.Slice(sortedUTXOs, func(i, j int) bool {
		return sortedUTXOs[i].ValueSats > sortedUTXOs[j].ValueSats
	})

	selected := []types.UTXO{}
	total := uint64(0)
	maxInputs := b.fixture.Policy.MaxInputs
	if maxInputs == 0 {
		maxInputs = 10000 // effectively unlimited
	}

	// Build a rough output set for realistic fee estimation (payments + change)
	roughOutputs := make([]types.Output, len(b.fixture.Payments)+1)
	for i, p := range b.fixture.Payments {
		roughOutputs[i] = types.Output{ScriptPubKeyHex: p.ScriptPubKeyHex}
	}
	roughOutputs[len(b.fixture.Payments)] = types.Output{ScriptPubKeyHex: b.fixture.Change.ScriptPubKeyHex}

	for _, utxo := range sortedUTXOs {
		if len(selected) >= maxInputs {
			break
		}
		selected = append(selected, utxo)
		total += utxo.ValueSats

		// Use the real vbytes estimator for accurate fee calculation
		vbytes := b.estimateVBytes(selected, roughOutputs, SequenceFinal)
		estimatedFee := uint64(math.Ceil(float64(vbytes) * b.fixture.FeeRateSatVB))
		if total >= targetAmount+estimatedFee {
			break
		}
	}

	if total < targetAmount {
		return nil, fmt.Errorf("insufficient funds: need %d, have %d", targetAmount, total)
	}

	return selected, nil
}

// buildOutputs constructs the output list with proper fee and change calculation
func (b *Builder) buildOutputs(
	selectedInputs []types.UTXO,
	totalPayment uint64,
	totalInput uint64,
	sequence uint32,
) ([]types.Output, *int, uint64, int, error) {
	// Try without change first
	outputsNoChange := make([]types.Output, len(b.fixture.Payments))
	for i, payment := range b.fixture.Payments {
		n := i
		isChange := false
		outputsNoChange[i] = types.Output{
			Address:         payment.Address,
			ScriptPubKeyHex: payment.ScriptPubKeyHex,
			ScriptType:      payment.ScriptType,
			ValueSats:       payment.ValueSats,
			N:               &n,
			IsChange:        &isChange,
		}
	}

	vbytesNoChange := b.estimateVBytes(selectedInputs, outputsNoChange, sequence)
	requiredFeeNoChange := uint64(math.Ceil(float64(vbytesNoChange) * b.fixture.FeeRateSatVB))

	if totalInput < totalPayment+requiredFeeNoChange {
		return nil, nil, 0, 0, errors.New("insufficient funds for payments and fee")
	}

	leftoverNoChange := totalInput - totalPayment - requiredFeeNoChange

	// If leftover is dust or less, send all (no change)
	if leftoverNoChange < DustThreshold {
		// Consume leftover as extra fee
		actualFee := totalInput - totalPayment
		return outputsNoChange, nil, actualFee, vbytesNoChange, nil
	}

	// Otherwise, create change output
	outputsWithChange := make([]types.Output, len(b.fixture.Payments)+1)
	for i, payment := range b.fixture.Payments {
		n := i
		isChange := false
		outputsWithChange[i] = types.Output{
			Address:         payment.Address,
			ScriptPubKeyHex: payment.ScriptPubKeyHex,
			ScriptType:      payment.ScriptType,
			ValueSats:       payment.ValueSats,
			N:               &n,
			IsChange:        &isChange,
		}
	}

	// Add change output (temporarily with 0 value to calculate size)
	changeIdx := len(b.fixture.Payments)
	changeN := changeIdx
	changeTrue := true
	changeOutput := types.Output{
		Address:         b.fixture.Change.Address,
		ScriptPubKeyHex: b.fixture.Change.ScriptPubKeyHex,
		ScriptType:      b.fixture.Change.ScriptType,
		ValueSats:       0,
		N:               &changeN,
		IsChange:        &changeTrue,
	}
	outputsWithChange[changeIdx] = changeOutput

	vbytesWithChange := b.estimateVBytes(selectedInputs, outputsWithChange, sequence)
	requiredFeeWithChange := uint64(math.Ceil(float64(vbytesWithChange) * b.fixture.FeeRateSatVB))

	if totalInput < totalPayment+requiredFeeWithChange {
		return nil, nil, 0, 0, errors.New("insufficient funds for payments, fee, and change")
	}

	changeValue := totalInput - totalPayment - requiredFeeWithChange

	// Check if change is dust
	if changeValue < DustThreshold {
		// Fallback to no change, consume as fee
		actualFee := totalInput - totalPayment
		return outputsNoChange, nil, actualFee, vbytesNoChange, nil
	}

	// Set change value
	outputsWithChange[changeIdx].ValueSats = changeValue
	changeIndexVal := changeIdx

	return outputsWithChange, &changeIndexVal, requiredFeeWithChange, vbytesWithChange, nil
}

// estimateVBytes estimates the virtual size of the transaction
func (b *Builder) estimateVBytes(inputs []types.UTXO, outputs []types.Output, sequence uint32) int {
	// Non-witness overhead: version(4) + input_count(1) + output_count(1) + locktime(4) = 10
	nonWitnessSize := 10
	witnessSize := 0
	hasWitness := false

	for _, input := range inputs {
		// Each input base (non-witness): txid(32) + vout(4) + scriptSig_len_varint(1) + sequence(4) = 41
		nonWitnessSize += 41

		switch input.ScriptType {
		case "p2wpkh":
			// Witness: items_count(1) + sig_len(1) + sig(72) + pubkey_len(1) + pubkey(33) = 108
			witnessSize += 108
			hasWitness = true
		case "p2pkh":
			// ScriptSig: push(1) + sig(72) + push(1) + pubkey(33) = 107
			nonWitnessSize += 107
		case "p2sh-p2wpkh":
			// ScriptSig: push_redeemscript(1) + redeemscript(22) = 23
			nonWitnessSize += 23
			// Witness: same as p2wpkh = 108
			witnessSize += 108
			hasWitness = true
		case "p2tr":
			// Witness: items_count(1) + sig_len(1) + schnorr_sig(64) = 66
			witnessSize += 66
			hasWitness = true
		default:
			// Default to p2wpkh
			witnessSize += 108
			hasWitness = true
		}
	}

	if hasWitness {
		// Witness includes marker(1) + flag(1)
		witnessSize += 2
		// Non-witness inputs in a segwit tx need empty witness (1 byte for 0 items)
		for _, input := range inputs {
			if input.ScriptType == "p2pkh" {
				witnessSize += 1
			}
		}
	}

	// Outputs
	for _, output := range outputs {
		// Each output: value(8) + scriptPubKey_len(1) + scriptPubKey
		scriptLen := len(output.ScriptPubKeyHex) / 2
		nonWitnessSize += 8 + 1 + scriptLen
	}

	// BIP141 weight = non_witness_size * 4 + witness_size * 1
	weight := nonWitnessSize*4 + witnessSize
	vbytes := int(math.Ceil(float64(weight) / 4.0))

	return vbytes
}

// calculateLocktimeAndSequence determines nLockTime and nSequence based on fixture
func (b *Builder) calculateLocktimeAndSequence() (uint32, uint32) {
	var locktime uint32
	var sequence uint32

	// Determine locktime
	if b.fixture.Locktime != nil {
		locktime = *b.fixture.Locktime
	} else if b.fixture.RBF && b.fixture.CurrentHeight != nil {
		// Anti-fee-sniping: use current height
		locktime = *b.fixture.CurrentHeight
	} else {
		locktime = 0
	}

	// Determine sequence based on fixture fields (not computed locktime value)
	if b.fixture.RBF {
		sequence = SequenceRBF
	} else if b.fixture.Locktime != nil {
		sequence = SequenceLocktime
	} else {
		sequence = SequenceFinal
	}

	return locktime, sequence
}

// buildPSBT constructs the PSBT
func (b *Builder) buildPSBT(
	selectedInputs []types.UTXO,
	outputs []types.Output,
	locktime uint32,
	sequence uint32,
) (string, error) {
	// Create a new transaction
	tx := wire.NewMsgTx(wire.TxVersion)
	tx.LockTime = locktime

	// Add inputs
	for _, input := range selectedInputs {
		txidBytes, err := hex.DecodeString(input.TxID)
		if err != nil {
			return "", fmt.Errorf("invalid txid: %w", err)
		}
		// Reverse byte order for little-endian
		for i, j := 0, len(txidBytes)-1; i < j; i, j = i+1, j-1 {
			txidBytes[i], txidBytes[j] = txidBytes[j], txidBytes[i]
		}
		hash, err := chainhash.NewHash(txidBytes)
		if err != nil {
			return "", fmt.Errorf("invalid hash: %w", err)
		}

		txIn := wire.NewTxIn(wire.NewOutPoint(hash, input.Vout), nil, nil)
		txIn.Sequence = sequence
		tx.AddTxIn(txIn)
	}

	// Add outputs
	for _, output := range outputs {
		scriptBytes, err := hex.DecodeString(output.ScriptPubKeyHex)
		if err != nil {
			return "", fmt.Errorf("invalid script pubkey: %w", err)
		}
		txOut := wire.NewTxOut(int64(output.ValueSats), scriptBytes)
		tx.AddTxOut(txOut)
	}

	// Create PSBT
	pkt, err := psbt.NewFromUnsignedTx(tx)
	if err != nil {
		return "", fmt.Errorf("failed to create PSBT: %w", err)
	}

	// Add prevout information for each input
	for i, input := range selectedInputs {
		scriptBytes, err := hex.DecodeString(input.ScriptPubKeyHex)
		if err != nil {
			return "", fmt.Errorf("invalid script pubkey: %w", err)
		}

		// For witness inputs, use WitnessUtxo
		if input.ScriptType == "p2wpkh" || input.ScriptType == "p2sh-p2wpkh" || input.ScriptType == "p2tr" {
			pkt.Inputs[i].WitnessUtxo = wire.NewTxOut(int64(input.ValueSats), scriptBytes)
		} else {
			// For non-witness inputs, we need the full previous transaction
			// Since we don't have it, we'll use WitnessUtxo as a fallback
			pkt.Inputs[i].WitnessUtxo = wire.NewTxOut(int64(input.ValueSats), scriptBytes)
		}
	}

	// Serialize PSBT to base64
	var buf bytes.Buffer
	if err := pkt.Serialize(&buf); err != nil {
		return "", fmt.Errorf("failed to serialize PSBT: %w", err)
	}

	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

// generateWarnings generates warnings based on the transaction
func (b *Builder) generateWarnings(
	feeSats uint64,
	feeRate float64,
	outputs []types.Output,
	changeIndex *int,
	sequence uint32,
) []types.Warning {
	warnings := []types.Warning{}

	// HIGH_FEE warning
	if feeSats > HighFeeSats || feeRate > HighFeeRateSatVB {
		warnings = append(warnings, types.Warning{
			Code: "HIGH_FEE",
		})
	}

	// DUST_CHANGE warning
	if changeIndex != nil {
		changeOutput := outputs[*changeIndex]
		if changeOutput.ValueSats < DustThreshold {
			warnings = append(warnings, types.Warning{
				Code: "DUST_CHANGE",
			})
		}
	}

	// SEND_ALL warning (no change output)
	if changeIndex == nil {
		warnings = append(warnings, types.Warning{
			Code: "SEND_ALL",
		})
	}

	// RBF_SIGNALING warning
	if sequence <= SequenceRBF {
		warnings = append(warnings, types.Warning{
			Code: "RBF_SIGNALING",
		})
	}

	return warnings
}

// getLocktimeType determines the locktime type
func (b *Builder) getLocktimeType(locktime uint32) string {
	if locktime == 0 {
		return "none"
	} else if locktime < LocktimeBoundary {
		return "block_height"
	} else {
		return "unix_timestamp"
	}
}

// validateFixture validates the fixture
func validateFixture(fixture *types.Fixture) error {
	if len(fixture.UTXOs) == 0 {
		return errors.New("no UTXOs provided")
	}
	if len(fixture.Payments) == 0 {
		return errors.New("no payments provided")
	}
	if fixture.FeeRateSatVB <= 0 {
		return errors.New("invalid fee rate")
	}
	return nil
}
