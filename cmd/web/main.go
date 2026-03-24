package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"coinsmith/internal/builder"
	"coinsmith/internal/types"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	// Routes
	http.HandleFunc("/api/health", healthHandler)
	http.HandleFunc("/api/build", buildHandler)
	http.HandleFunc("/", indexHandler)

	addr := fmt.Sprintf("127.0.0.1:%s", port)
	url := fmt.Sprintf("http://%s", addr)

	// Print URL to stdout (required by spec)
	fmt.Println(url)

	// Start server
	log.Printf("Starting server on %s\n", url)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}

func buildHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse fixture from request body
	var fixture types.Fixture
	if err := json.NewDecoder(r.Body).Decode(&fixture); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(types.Report{
			OK:       false,
			Warnings: []types.Warning{},
			Error: &types.ErrorInfo{
				Code:    "INVALID_FIXTURE",
				Message: fmt.Sprintf("failed to parse fixture JSON: %v", err),
			},
		})
		return
	}

	// Build transaction
	b, err := builder.NewBuilder(&fixture)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(types.Report{
			OK:       false,
			Warnings: []types.Warning{},
			Error: &types.ErrorInfo{
				Code:    "INVALID_FIXTURE",
				Message: err.Error(),
			},
		})
		return
	}

	result, err := b.Build()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(types.Report{
			OK:       false,
			Warnings: []types.Warning{},
			Error: &types.ErrorInfo{
				Code:    "BUILD_FAILED",
				Message: err.Error(),
			},
		})
		return
	}

	// Create report
	warnings := result.Warnings
	if warnings == nil {
		warnings = []types.Warning{}
	}

	report := types.Report{
		OK:             true,
		Network:        fixture.Network,
		Strategy:       "greedy",
		SelectedInputs: result.SelectedInputs,
		Outputs:        result.Outputs,
		ChangeIndex:    result.ChangeIndex,
		FeeSats:        result.FeeSats,
		FeeRateSatVB:   result.FeeRateSatVB,
		VBytes:         result.VBytes,
		RBFSignaling:   result.RBFSignaling,
		Locktime:       result.Locktime,
		LocktimeType:   result.LocktimeType,
		PSBTBase64:     result.PSBTBase64,
		Warnings:       warnings,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(report)
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(htmlContent))
}

const htmlContent = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Coin Smith - PSBT Transaction Builder</title>
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
            max-width: 1200px;
            margin: 0 auto;
            padding: 20px;
            background: #f5f5f5;
        }
        h1 {
            color: #333;
            border-bottom: 3px solid #f7931a;
            padding-bottom: 10px;
        }
        h2 {
            color: #555;
            margin-top: 30px;
        }
        .container {
            background: white;
            border-radius: 8px;
            padding: 20px;
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
            margin-bottom: 20px;
        }
        textarea {
            width: 100%;
            min-height: 200px;
            padding: 10px;
            border: 1px solid #ddd;
            border-radius: 4px;
            font-family: monospace;
            font-size: 12px;
        }
        button {
            background: #f7931a;
            color: white;
            border: none;
            padding: 12px 24px;
            border-radius: 4px;
            cursor: pointer;
            font-size: 16px;
            font-weight: bold;
        }
        button:hover {
            background: #e08716;
        }
        button:disabled {
            background: #ccc;
            cursor: not-allowed;
        }
        .result {
            display: none;
        }
        .result.show {
            display: block;
        }
        .info-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
            gap: 15px;
            margin: 20px 0;
        }
        .info-item {
            background: #f9f9f9;
            padding: 15px;
            border-radius: 4px;
            border-left: 4px solid #f7931a;
        }
        .info-label {
            font-size: 12px;
            color: #666;
            text-transform: uppercase;
            margin-bottom: 5px;
        }
        .info-value {
            font-size: 18px;
            font-weight: bold;
            color: #333;
        }
        .utxo-list, .output-list {
            display: grid;
            gap: 10px;
        }
        .utxo-item, .output-item {
            background: #f9f9f9;
            padding: 15px;
            border-radius: 4px;
            border: 1px solid #e0e0e0;
        }
        .change-badge {
            background: #4CAF50;
            color: white;
            padding: 4px 8px;
            border-radius: 4px;
            font-size: 12px;
            font-weight: bold;
            margin-left: 10px;
        }
        .warning-badge {
            background: #ff9800;
            color: white;
            padding: 4px 8px;
            border-radius: 4px;
            font-size: 12px;
            font-weight: bold;
            margin-left: 10px;
        }
        .rbf-badge {
            background: #2196F3;
            color: white;
            padding: 4px 8px;
            border-radius: 4px;
            font-size: 12px;
            font-weight: bold;
            margin-left: 10px;
        }
        .warning-list {
            background: #fff3cd;
            border: 1px solid #ffc107;
            border-radius: 4px;
            padding: 15px;
            margin: 20px 0;
        }
        .warning-item {
            margin: 5px 0;
            font-weight: bold;
            color: #856404;
        }
        .error {
            background: #f8d7da;
            border: 1px solid #f5c6cb;
            border-radius: 4px;
            padding: 15px;
            color: #721c24;
        }
        .mono {
            font-family: monospace;
            word-break: break-all;
            font-size: 12px;
        }
        .locktime-info {
            background: #e3f2fd;
            border-left: 4px solid #2196F3;
            padding: 15px;
            border-radius: 4px;
            margin: 20px 0;
        }
    </style>
</head>
<body>
    <h1>🪙 Coin Smith - PSBT Transaction Builder</h1>
    
    <div class="container">
        <h2>Load Fixture</h2>
        <p>Paste your fixture JSON below and click "Build Transaction" to create a PSBT.</p>
        <textarea id="fixtureInput" placeholder="Paste your fixture JSON here...">{
  "network": "mainnet",
  "utxos": [
    {
      "txid": "1111111111111111111111111111111111111111111111111111111111111111",
      "vout": 0,
      "value_sats": 100000,
      "script_pubkey_hex": "00141111111111111111111111111111111111111111",
      "script_type": "p2wpkh",
      "address": "bc1qzyg3zyg3zyg3zyg3zyg3zyg3zyg3zyg3h8ffkz"
    }
  ],
  "payments": [
    {
      "address": "bc1qyysjzgfpyysjzgfpyysjzgfpyysjzgfpf7224r",
      "script_pubkey_hex": "00142121212121212121212121212121212121212121",
      "script_type": "p2wpkh",
      "value_sats": 70000
    }
  ],
  "change": {
    "address": "bc1qxycnzvf3xycnzvf3xycnzvf3xycnzvf36suk2s",
    "script_pubkey_hex": "00143131313131313131313131313131313131313131",
    "script_type": "p2wpkh"
  },
  "fee_rate_sat_vb": 5
}</textarea>
        <br><br>
        <button id="buildBtn" onclick="buildTransaction()">Build Transaction</button>
    </div>

    <div id="resultContainer" class="result">
        <div class="container">
            <h2>Transaction Summary</h2>
            <div class="info-grid">
                <div class="info-item">
                    <div class="info-label">Network</div>
                    <div class="info-value" id="network">-</div>
                </div>
                <div class="info-item">
                    <div class="info-label">Strategy</div>
                    <div class="info-value" id="strategy">-</div>
                </div>
                <div class="info-item">
                    <div class="info-label">Total Inputs</div>
                    <div class="info-value" id="totalInputs">-</div>
                </div>
                <div class="info-item">
                    <div class="info-label">Total Outputs</div>
                    <div class="info-value" id="totalOutputs">-</div>
                </div>
                <div class="info-item">
                    <div class="info-label">Fee (sats)</div>
                    <div class="info-value" id="feeSats">-</div>
                </div>
                <div class="info-item">
                    <div class="info-label">Fee Rate (sat/vB)</div>
                    <div class="info-value" id="feeRate">-</div>
                </div>
                <div class="info-item">
                    <div class="info-label">Transaction Size</div>
                    <div class="info-value" id="vbytes">-</div>
                </div>
                <div class="info-item">
                    <div class="info-label">RBF Signaling</div>
                    <div class="info-value" id="rbfSignaling">-</div>
                </div>
            </div>

            <div id="locktimeContainer" style="display: none;" class="locktime-info">
                <strong>⏰ Locktime Information</strong><br>
                Value: <span id="locktimeValue">-</span><br>
                Type: <span id="locktimeType">-</span>
            </div>

            <div id="warningsContainer" style="display: none;" class="warning-list">
                <strong>⚠️ Warnings</strong>
                <div id="warningsList"></div>
            </div>
        </div>

        <div class="container">
            <h2>Selected Inputs (UTXOs)</h2>
            <div id="inputsList" class="utxo-list"></div>
        </div>

        <div class="container">
            <h2>Transaction Outputs</h2>
            <div id="outputsList" class="output-list"></div>
        </div>

        <div class="container">
            <h2>PSBT (Base64)</h2>
            <div class="mono" id="psbtBase64">-</div>
        </div>
    </div>

    <div id="errorContainer" class="container" style="display: none;">
        <h2>Error</h2>
        <div class="error">
            <strong id="errorCode">-</strong>: <span id="errorMessage">-</span>
        </div>
    </div>

    <script>
        async function buildTransaction() {
            const fixtureInput = document.getElementById('fixtureInput').value;
            const buildBtn = document.getElementById('buildBtn');
            const resultContainer = document.getElementById('resultContainer');
            const errorContainer = document.getElementById('errorContainer');

            // Reset display
            resultContainer.classList.remove('show');
            errorContainer.style.display = 'none';

            // Parse fixture
            let fixture;
            try {
                fixture = JSON.parse(fixtureInput);
            } catch (e) {
                showError('INVALID_JSON', 'Failed to parse fixture JSON: ' + e.message);
                return;
            }

            // Disable button
            buildBtn.disabled = true;
            buildBtn.textContent = 'Building...';

            try {
                // Call API
                const response = await fetch('/api/build', {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json'
                    },
                    body: JSON.stringify(fixture)
                });

                const result = await response.json();

                if (!result.ok) {
                    showError(result.error.code, result.error.message);
                    return;
                }

                // Display results
                displayResults(result);
                resultContainer.classList.add('show');

            } catch (e) {
                showError('REQUEST_FAILED', 'Failed to build transaction: ' + e.message);
            } finally {
                buildBtn.disabled = false;
                buildBtn.textContent = 'Build Transaction';
            }
        }

        function displayResults(result) {
            // Summary
            document.getElementById('network').textContent = result.network;
            document.getElementById('strategy').textContent = result.strategy;
            document.getElementById('totalInputs').textContent = result.selected_inputs.length;
            document.getElementById('totalOutputs').textContent = result.outputs.length;
            document.getElementById('feeSats').textContent = result.fee_sats.toLocaleString();
            document.getElementById('feeRate').textContent = result.fee_rate_sat_vb.toFixed(2);
            document.getElementById('vbytes').textContent = result.vbytes + ' vB';
            document.getElementById('rbfSignaling').textContent = result.rbf_signaling ? 'Yes ✓' : 'No';

            // Locktime
            if (result.locktime > 0) {
                document.getElementById('locktimeContainer').style.display = 'block';
                document.getElementById('locktimeValue').textContent = result.locktime;
                document.getElementById('locktimeType').textContent = result.locktime_type;
            } else {
                document.getElementById('locktimeContainer').style.display = 'none';
            }

            // Warnings
            if (result.warnings && result.warnings.length > 0) {
                document.getElementById('warningsContainer').style.display = 'block';
                const warningsList = document.getElementById('warningsList');
                warningsList.innerHTML = '';
                result.warnings.forEach(warning => {
                    const div = document.createElement('div');
                    div.className = 'warning-item';
                    div.textContent = warning.code;
                    warningsList.appendChild(div);
                });
            } else {
                document.getElementById('warningsContainer').style.display = 'none';
            }

            // Inputs
            const inputsList = document.getElementById('inputsList');
            inputsList.innerHTML = '';
            result.selected_inputs.forEach((input, idx) => {
                const div = document.createElement('div');
                div.className = 'utxo-item';
                div.innerHTML = '<strong>Input #' + (idx + 1) + '</strong><br>' +
                    '<strong>Type:</strong> ' + input.script_type + '<br>' +
                    '<strong>Value:</strong> ' + input.value_sats.toLocaleString() + ' sats<br>' +
                    '<strong>Address:</strong> <span class="mono">' + input.address + '</span><br>' +
                    '<strong>TxID:</strong> <span class="mono">' + input.txid + ':' + input.vout + '</span>';
                inputsList.appendChild(div);
            });

            // Outputs
            const outputsList = document.getElementById('outputsList');
            outputsList.innerHTML = '';
            result.outputs.forEach((output, idx) => {
                const div = document.createElement('div');
                div.className = 'output-item';
                const changeBadge = output.is_change ? '<span class="change-badge">CHANGE</span>' : '';
                div.innerHTML = '<strong>Output #' + (idx + 1) + '</strong> ' + changeBadge + '<br>' +
                    '<strong>Type:</strong> ' + output.script_type + '<br>' +
                    '<strong>Value:</strong> ' + output.value_sats.toLocaleString() + ' sats<br>' +
                    '<strong>Address:</strong> <span class="mono">' + output.address + '</span>';
                outputsList.appendChild(div);
            });

            // PSBT
            document.getElementById('psbtBase64').textContent = result.psbt_base64;
        }

        function showError(code, message) {
            document.getElementById('errorCode').textContent = code;
            document.getElementById('errorMessage').textContent = message;
            document.getElementById('errorContainer').style.display = 'block';
        }
    </script>
</body>
</html>
`
