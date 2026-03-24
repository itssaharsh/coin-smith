package types

// Fixture represents the input JSON structure
type Fixture struct {
	Network       string   `json:"network"`
	UTXOs         []UTXO   `json:"utxos"`
	Payments      []Output `json:"payments"`
	Change        Output   `json:"change"`
	FeeRateSatVB  float64  `json:"fee_rate_sat_vb"`
	RBF           bool     `json:"rbf,omitempty"`
	Locktime      *uint32  `json:"locktime,omitempty"`
	CurrentHeight *uint32  `json:"current_height,omitempty"`
	Policy        Policy   `json:"policy,omitempty"`
}

// UTXO represents an unspent transaction output
type UTXO struct {
	TxID            string `json:"txid"`
	Vout            uint32 `json:"vout"`
	ValueSats       uint64 `json:"value_sats"`
	ScriptPubKeyHex string `json:"script_pubkey_hex"`
	ScriptType      string `json:"script_type"`
	Address         string `json:"address"`
}

// Output represents a transaction output (payment or change)
type Output struct {
	Address         string `json:"address"`
	ScriptPubKeyHex string `json:"script_pubkey_hex"`
	ScriptType      string `json:"script_type"`
	ValueSats       uint64 `json:"value_sats,omitempty"`
	N               *int   `json:"n,omitempty"`
	IsChange        *bool  `json:"is_change,omitempty"`
}

// Policy contains constraints for the transaction
type Policy struct {
	MaxInputs int `json:"max_inputs,omitempty"`
}

// Report represents the output JSON structure
type Report struct {
	OK              bool       `json:"ok"`
	Network         string     `json:"network"`
	Strategy        string     `json:"strategy"`
	SelectedInputs  []UTXO     `json:"selected_inputs"`
	Outputs         []Output   `json:"outputs"`
	ChangeIndex     *int       `json:"change_index"`
	FeeSats         uint64     `json:"fee_sats"`
	FeeRateSatVB    float64    `json:"fee_rate_sat_vb"`
	VBytes          int        `json:"vbytes"`
	RBFSignaling    bool       `json:"rbf_signaling"`
	Locktime        uint32     `json:"locktime"`
	LocktimeType    string     `json:"locktime_type"`
	PSBTBase64      string     `json:"psbt_base64"`
	Warnings        []Warning  `json:"warnings"`
	Error           *ErrorInfo `json:"error,omitempty"`
}

// Warning represents a warning in the report
type Warning struct {
	Code    string `json:"code"`
	Message string `json:"message,omitempty"`
}

// ErrorInfo represents an error in the report
type ErrorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// BuildResult contains the result of building a transaction
type BuildResult struct {
	SelectedInputs []UTXO
	Outputs        []Output
	ChangeIndex    *int
	FeeSats        uint64
	FeeRateSatVB   float64
	VBytes         int
	Locktime       uint32
	LocktimeType   string
	RBFSignaling   bool
	PSBTBase64     string
	Warnings       []Warning
}
