package builder

import (
	"coinsmith/internal/types"
	"testing"
)

func TestNewBuilder_ValidFixture(t *testing.T) {
	fixture := &types.Fixture{
		Network: "mainnet",
		UTXOs: []types.UTXO{
			{
				TxID:            "1111111111111111111111111111111111111111111111111111111111111111",
				Vout:            0,
				ValueSats:       100000,
				ScriptPubKeyHex: "00141111111111111111111111111111111111111111",
				ScriptType:      "p2wpkh",
				Address:         "bc1qzyg3zyg3zyg3zyg3zyg3zyg3zyg3zyg3h8ffkz",
			},
		},
		Payments: []types.Output{
			{
				Address:         "bc1qyysjzgfpyysjzgfpyysjzgfpyysjzgfpf7224r",
				ScriptPubKeyHex: "00142121212121212121212121212121212121212121",
				ScriptType:      "p2wpkh",
				ValueSats:       70000,
			},
		},
		Change: types.Output{
			Address:         "bc1qxycnzvf3xycnzvf3xycnzvf3xycnzvf36suk2s",
			ScriptPubKeyHex: "00143131313131313131313131313131313131313131",
			ScriptType:      "p2wpkh",
		},
		FeeRateSatVB: 5.0,
	}

	builder, err := NewBuilder(fixture)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if builder == nil {
		t.Fatal("Expected builder, got nil")
	}
}

func TestNewBuilder_InvalidNetwork(t *testing.T) {
	fixture := &types.Fixture{
		Network: "invalid",
		UTXOs: []types.UTXO{
			{TxID: "abc", Vout: 0, ValueSats: 100000},
		},
		Payments: []types.Output{
			{ValueSats: 50000},
		},
		FeeRateSatVB: 5.0,
	}

	_, err := NewBuilder(fixture)
	if err == nil {
		t.Fatal("Expected error for invalid network, got nil")
	}
}

func TestNewBuilder_NoUTXOs(t *testing.T) {
	fixture := &types.Fixture{
		Network:      "mainnet",
		UTXOs:        []types.UTXO{},
		Payments:     []types.Output{{ValueSats: 50000}},
		FeeRateSatVB: 5.0,
	}

	_, err := NewBuilder(fixture)
	if err == nil {
		t.Fatal("Expected error for no UTXOs, got nil")
	}
}

func TestNewBuilder_NoPayments(t *testing.T) {
	fixture := &types.Fixture{
		Network: "mainnet",
		UTXOs: []types.UTXO{
			{TxID: "abc", Vout: 0, ValueSats: 100000},
		},
		Payments:     []types.Output{},
		FeeRateSatVB: 5.0,
	}

	_, err := NewBuilder(fixture)
	if err == nil {
		t.Fatal("Expected error for no payments, got nil")
	}
}

func TestNewBuilder_InvalidFeeRate(t *testing.T) {
	fixture := &types.Fixture{
		Network: "mainnet",
		UTXOs: []types.UTXO{
			{TxID: "abc", Vout: 0, ValueSats: 100000},
		},
		Payments:     []types.Output{{ValueSats: 50000}},
		FeeRateSatVB: 0,
	}

	_, err := NewBuilder(fixture)
	if err == nil {
		t.Fatal("Expected error for invalid fee rate, got nil")
	}
}

func TestSelectCoins_SingleUTXO(t *testing.T) {
	fixture := &types.Fixture{
		Network: "mainnet",
		UTXOs: []types.UTXO{
			{
				TxID:      "abc",
				Vout:      0,
				ValueSats: 100000,
			},
		},
		Payments: []types.Output{
			{ValueSats: 50000},
		},
		FeeRateSatVB: 5.0,
	}

	builder, _ := NewBuilder(fixture)
	selected, err := builder.selectCoins(50000)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(selected) != 1 {
		t.Fatalf("Expected 1 selected input, got %d", len(selected))
	}
}

func TestSelectCoins_MultipleUTXOs(t *testing.T) {
	fixture := &types.Fixture{
		Network: "mainnet",
		UTXOs: []types.UTXO{
			{TxID: "abc1", Vout: 0, ValueSats: 30000},
			{TxID: "abc2", Vout: 0, ValueSats: 40000},
			{TxID: "abc3", Vout: 0, ValueSats: 50000},
		},
		Payments:     []types.Output{{ValueSats: 60000}},
		FeeRateSatVB: 5.0,
	}

	builder, _ := NewBuilder(fixture)
	selected, err := builder.selectCoins(60000)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(selected) < 2 {
		t.Fatalf("Expected at least 2 selected inputs, got %d", len(selected))
	}
}

func TestSelectCoins_InsufficientFunds(t *testing.T) {
	fixture := &types.Fixture{
		Network: "mainnet",
		UTXOs: []types.UTXO{
			{TxID: "abc", Vout: 0, ValueSats: 10000},
		},
		Payments:     []types.Output{{ValueSats: 50000}},
		FeeRateSatVB: 5.0,
	}

	builder, _ := NewBuilder(fixture)
	_, err := builder.selectCoins(50000)
	if err == nil {
		t.Fatal("Expected error for insufficient funds, got nil")
	}
}

func TestSelectCoins_MaxInputsConstraint(t *testing.T) {
	fixture := &types.Fixture{
		Network: "mainnet",
		UTXOs: []types.UTXO{
			{TxID: "abc1", Vout: 0, ValueSats: 30000},
			{TxID: "abc2", Vout: 0, ValueSats: 25000},
			{TxID: "abc3", Vout: 0, ValueSats: 20000},
			{TxID: "abc4", Vout: 0, ValueSats: 15000},
			{TxID: "abc5", Vout: 0, ValueSats: 10000},
		},
		Payments:     []types.Output{{ValueSats: 40000}},
		FeeRateSatVB: 5.0,
		Policy:       types.Policy{MaxInputs: 2},
	}

	builder, _ := NewBuilder(fixture)
	selected, err := builder.selectCoins(40000)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(selected) > 2 {
		t.Fatalf("Expected at most 2 selected inputs, got %d", len(selected))
	}
}

func TestCalculateLocktimeAndSequence_NoRBFNoLocktime(t *testing.T) {
	fixture := &types.Fixture{
		Network:      "mainnet",
		UTXOs:        []types.UTXO{{TxID: "abc", Vout: 0, ValueSats: 100000}},
		Payments:     []types.Output{{ValueSats: 50000}},
		FeeRateSatVB: 5.0,
	}

	builder, _ := NewBuilder(fixture)
	locktime, sequence := builder.calculateLocktimeAndSequence()
	if locktime != 0 {
		t.Errorf("Expected locktime 0, got %d", locktime)
	}
	if sequence != SequenceFinal {
		t.Errorf("Expected sequence %d, got %d", SequenceFinal, sequence)
	}
}

func TestCalculateLocktimeAndSequence_RBFOnly(t *testing.T) {
	fixture := &types.Fixture{
		Network:      "mainnet",
		UTXOs:        []types.UTXO{{TxID: "abc", Vout: 0, ValueSats: 100000}},
		Payments:     []types.Output{{ValueSats: 50000}},
		FeeRateSatVB: 5.0,
		RBF:          true,
	}

	builder, _ := NewBuilder(fixture)
	locktime, sequence := builder.calculateLocktimeAndSequence()
	if locktime != 0 {
		t.Errorf("Expected locktime 0, got %d", locktime)
	}
	if sequence != SequenceRBF {
		t.Errorf("Expected sequence %d, got %d", SequenceRBF, sequence)
	}
}

func TestCalculateLocktimeAndSequence_LocktimeOnly(t *testing.T) {
	lt := uint32(850000)
	fixture := &types.Fixture{
		Network:      "mainnet",
		UTXOs:        []types.UTXO{{TxID: "abc", Vout: 0, ValueSats: 100000}},
		Payments:     []types.Output{{ValueSats: 50000}},
		FeeRateSatVB: 5.0,
		Locktime:     &lt,
	}

	builder, _ := NewBuilder(fixture)
	locktime, sequence := builder.calculateLocktimeAndSequence()
	if locktime != 850000 {
		t.Errorf("Expected locktime 850000, got %d", locktime)
	}
	if sequence != SequenceLocktime {
		t.Errorf("Expected sequence %d, got %d", SequenceLocktime, sequence)
	}
}

func TestCalculateLocktimeAndSequence_RBFWithLocktime(t *testing.T) {
	lt := uint32(850000)
	fixture := &types.Fixture{
		Network:      "mainnet",
		UTXOs:        []types.UTXO{{TxID: "abc", Vout: 0, ValueSats: 100000}},
		Payments:     []types.Output{{ValueSats: 50000}},
		FeeRateSatVB: 5.0,
		RBF:          true,
		Locktime:     &lt,
	}

	builder, _ := NewBuilder(fixture)
	locktime, sequence := builder.calculateLocktimeAndSequence()
	if locktime != 850000 {
		t.Errorf("Expected locktime 850000, got %d", locktime)
	}
	if sequence != SequenceRBF {
		t.Errorf("Expected sequence %d, got %d", SequenceRBF, sequence)
	}
}

func TestCalculateLocktimeAndSequence_AntiFeeSnipingtest(t *testing.T) {
	ch := uint32(860000)
	fixture := &types.Fixture{
		Network:       "mainnet",
		UTXOs:         []types.UTXO{{TxID: "abc", Vout: 0, ValueSats: 100000}},
		Payments:      []types.Output{{ValueSats: 50000}},
		FeeRateSatVB:  5.0,
		RBF:           true,
		CurrentHeight: &ch,
	}

	builder, _ := NewBuilder(fixture)
	locktime, sequence := builder.calculateLocktimeAndSequence()
	if locktime != 860000 {
		t.Errorf("Expected locktime 860000, got %d", locktime)
	}
	if sequence != SequenceRBF {
		t.Errorf("Expected sequence %d, got %d", SequenceRBF, sequence)
	}
}

func TestGetLocktimeType_None(t *testing.T) {
	fixture := &types.Fixture{
		Network:      "mainnet",
		UTXOs:        []types.UTXO{{TxID: "abc", Vout: 0, ValueSats: 100000}},
		Payments:     []types.Output{{ValueSats: 50000}},
		FeeRateSatVB: 5.0,
	}

	builder, _ := NewBuilder(fixture)
	locktimeType := builder.getLocktimeType(0)
	if locktimeType != "none" {
		t.Errorf("Expected locktime type 'none', got '%s'", locktimeType)
	}
}

func TestGetLocktimeType_BlockHeight(t *testing.T) {
	fixture := &types.Fixture{
		Network:      "mainnet",
		UTXOs:        []types.UTXO{{TxID: "abc", Vout: 0, ValueSats: 100000}},
		Payments:     []types.Output{{ValueSats: 50000}},
		FeeRateSatVB: 5.0,
	}

	builder, _ := NewBuilder(fixture)
	locktimeType := builder.getLocktimeType(850000)
	if locktimeType != "block_height" {
		t.Errorf("Expected locktime type 'block_height', got '%s'", locktimeType)
	}
}

func TestGetLocktimeType_UnixTimestamp(t *testing.T) {
	fixture := &types.Fixture{
		Network:      "mainnet",
		UTXOs:        []types.UTXO{{TxID: "abc", Vout: 0, ValueSats: 100000}},
		Payments:     []types.Output{{ValueSats: 50000}},
		FeeRateSatVB: 5.0,
	}

	builder, _ := NewBuilder(fixture)
	locktimeType := builder.getLocktimeType(1700000000)
	if locktimeType != "unix_timestamp" {
		t.Errorf("Expected locktime type 'unix_timestamp', got '%s'", locktimeType)
	}
}

func TestGetLocktimeType_Boundary(t *testing.T) {
	fixture := &types.Fixture{
		Network:      "mainnet",
		UTXOs:        []types.UTXO{{TxID: "abc", Vout: 0, ValueSats: 100000}},
		Payments:     []types.Output{{ValueSats: 50000}},
		FeeRateSatVB: 5.0,
	}

	builder, _ := NewBuilder(fixture)
	locktimeType := builder.getLocktimeType(499999999)
	if locktimeType != "block_height" {
		t.Errorf("Expected locktime type 'block_height', got '%s'", locktimeType)
	}

	locktimeType = builder.getLocktimeType(500000000)
	if locktimeType != "unix_timestamp" {
		t.Errorf("Expected locktime type 'unix_timestamp', got '%s'", locktimeType)
	}
}

func TestEstimateVBytes_P2WPKH(t *testing.T) {
	fixture := &types.Fixture{
		Network:      "mainnet",
		UTXOs:        []types.UTXO{{TxID: "abc", Vout: 0, ValueSats: 100000, ScriptType: "p2wpkh"}},
		Payments:     []types.Output{{ValueSats: 50000}},
		FeeRateSatVB: 5.0,
	}

	builder, _ := NewBuilder(fixture)
	inputs := []types.UTXO{{ScriptType: "p2wpkh"}}
	n := 0
	isChange := false
	outputs := []types.Output{
		{ScriptPubKeyHex: "00141111111111111111111111111111111111111111", N: &n, IsChange: &isChange},
	}
	vbytes := builder.estimateVBytes(inputs, outputs, SequenceFinal)

	// Rough estimate: 1 p2wpkh input + 1 p2wpkh output should be around 110 vbytes
	if vbytes < 100 || vbytes > 200 {
		t.Errorf("Expected vbytes around 110, got %d", vbytes)
	}
}

func TestGenerateWarnings_HighFee(t *testing.T) {
	fixture := &types.Fixture{
		Network:      "mainnet",
		UTXOs:        []types.UTXO{{TxID: "abc", Vout: 0, ValueSats: 2000000}},
		Payments:     []types.Output{{ValueSats: 50000}},
		FeeRateSatVB: 5.0,
	}

	builder, _ := NewBuilder(fixture)
	n := 0
	isChange := false
	outputs := []types.Output{{N: &n, IsChange: &isChange}}
	warnings := builder.generateWarnings(1500000, 5.0, outputs, nil, SequenceFinal)

	found := false
	for _, w := range warnings {
		if w.Code == "HIGH_FEE" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected HIGH_FEE warning")
	}
}

func TestGenerateWarnings_SendAll(t *testing.T) {
	fixture := &types.Fixture{
		Network:      "mainnet",
		UTXOs:        []types.UTXO{{TxID: "abc", Vout: 0, ValueSats: 100000}},
		Payments:     []types.Output{{ValueSats: 50000}},
		FeeRateSatVB: 5.0,
	}

	builder, _ := NewBuilder(fixture)
	n := 0
	isChange := false
	outputs := []types.Output{{N: &n, IsChange: &isChange}}
	warnings := builder.generateWarnings(1000, 5.0, outputs, nil, SequenceFinal)

	found := false
	for _, w := range warnings {
		if w.Code == "SEND_ALL" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected SEND_ALL warning")
	}
}

func TestGenerateWarnings_RBFSignaling(t *testing.T) {
	fixture := &types.Fixture{
		Network:      "mainnet",
		UTXOs:        []types.UTXO{{TxID: "abc", Vout: 0, ValueSats: 100000}},
		Payments:     []types.Output{{ValueSats: 50000}},
		FeeRateSatVB: 5.0,
		RBF:          true,
	}

	builder, _ := NewBuilder(fixture)
	n := 0
	n2 := 1
	isChange := false
	changeTrue := true
	outputs := []types.Output{
		{N: &n, IsChange: &isChange},
		{N: &n2, IsChange: &changeTrue, ValueSats: 49000},
	}
	changeIdx := 1
	warnings := builder.generateWarnings(1000, 5.0, outputs, &changeIdx, SequenceRBF)

	found := false
	for _, w := range warnings {
		if w.Code == "RBF_SIGNALING" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected RBF_SIGNALING warning")
	}
}

func TestBuild_BasicChange(t *testing.T) {
	fixture := &types.Fixture{
		Network: "mainnet",
		UTXOs: []types.UTXO{
			{
				TxID:            "1111111111111111111111111111111111111111111111111111111111111111",
				Vout:            0,
				ValueSats:       100000,
				ScriptPubKeyHex: "00141111111111111111111111111111111111111111",
				ScriptType:      "p2wpkh",
				Address:         "bc1qzyg3zyg3zyg3zyg3zyg3zyg3zyg3zyg3h8ffkz",
			},
		},
		Payments: []types.Output{
			{
				Address:         "bc1qyysjzgfpyysjzgfpyysjzgfpyysjzgfpf7224r",
				ScriptPubKeyHex: "00142121212121212121212121212121212121212121",
				ScriptType:      "p2wpkh",
				ValueSats:       70000,
			},
		},
		Change: types.Output{
			Address:         "bc1qxycnzvf3xycnzvf3xycnzvf3xycnzvf36suk2s",
			ScriptPubKeyHex: "00143131313131313131313131313131313131313131",
			ScriptType:      "p2wpkh",
		},
		FeeRateSatVB: 5.0,
	}

	builder, err := NewBuilder(fixture)
	if err != nil {
		t.Fatalf("Failed to create builder: %v", err)
	}

	result, err := builder.Build()
	if err != nil {
		t.Fatalf("Failed to build: %v", err)
	}

	// Check that we have 1 input
	if len(result.SelectedInputs) != 1 {
		t.Errorf("Expected 1 input, got %d", len(result.SelectedInputs))
	}

	// Check that we have 2 outputs (payment + change)
	if len(result.Outputs) != 2 {
		t.Errorf("Expected 2 outputs, got %d", len(result.Outputs))
	}

	// Check that change index is set
	if result.ChangeIndex == nil {
		t.Error("Expected change index to be set")
	}

	// Check balance
	totalInput := uint64(0)
	for _, in := range result.SelectedInputs {
		totalInput += in.ValueSats
	}

	totalOutput := uint64(0)
	for _, out := range result.Outputs {
		totalOutput += out.ValueSats
	}

	if totalInput != totalOutput+result.FeeSats {
		t.Errorf("Balance mismatch: %d != %d + %d", totalInput, totalOutput, result.FeeSats)
	}

	// Check PSBT is not empty
	if result.PSBTBase64 == "" {
		t.Error("Expected PSBT to be generated")
	}
}
