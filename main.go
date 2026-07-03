package main

import (
    "encoding/json"
    "flag"
    "fmt"
    "io"
    "log"
    "net/http"
    "os"
    "strings"

    "Dentifier/mask"
)

// ServerRequest はREST APIのリクエストボディです。
type ServerRequest struct {
    Text   string      `json:"text"`
    Config mask.Config `json:"config"`
}

func main() {
    serverMode := flag.Bool("server", false, "Start in local REST API server mode")
    port := flag.Int("port", 8080, "Port for the REST API server")
    jsonOut := flag.Bool("json", false, "Output result as JSON in CLI mode")
    
    // 各マスキング機能のON/OFFフラグ（CLIモード用）
    enableKagome := flag.Bool("kagome", true, "Enable Kagome morphological analysis")
    enableHeuristics := flag.Bool("heuristics", true, "Enable rules-based heuristics")
    enableRegex := flag.Bool("regex", true, "Enable regular expressions")
    enableEntropy := flag.Bool("entropy", true, "Enable Shannon entropy scanner")
    
    flag.Parse()

    masker := mask.NewMasker()

    if *serverMode {
        runServer(*port, masker)
        return
    }

    // CLIモードの処理
    var text string
    if flag.NArg() > 0 {
        text = strings.Join(flag.Args(), " ")
    } else {
        // 標準入力からのデータ読み込み
        stat, _ := os.Stdin.Stat()
        if (stat.Mode() & os.ModeCharDevice) != 0 {
            // パイプ等からの入力がない場合、ヘルプを表示して終了
            fmt.Println("Usage: Dentifier [options] <text>")
            fmt.Println("   Or: echo \"text\" | Dentifier [options]")
            flag.Usage()
            os.Exit(1)
        }
        bytes, err := io.ReadAll(os.Stdin)
        if err != nil {
            log.Fatalf("failed to read from stdin: %v", err)
        }
        text = string(bytes)
    }

    cfg := mask.Config{
        EnableKagome:     *enableKagome,
        EnableHeuristics: *enableHeuristics,
        EnableRegex:      *enableRegex,
        EnableEntropy:    *enableEntropy,
    }

    result, err := masker.Mask(text, cfg)
    if err != nil {
        log.Fatalf("mask error: %v", err)
    }

    if *jsonOut {
        // JSON形式での出力
        encoder := json.NewEncoder(os.Stdout)
        encoder.SetIndent("", "    ")
        if err := encoder.Encode(result); err != nil {
            log.Fatalf("failed to encode result to json: %v", err)
        }
    } else {
        // テキストのみの出力
        fmt.Print(result.MaskedText)
    }
}

// runServer はローカルREST APIサーバーを起動します。
func runServer(port int, masker *mask.Masker) {
    http.HandleFunc("/mask", func(w http.ResponseWriter, r *http.Request) {
        // CORS対応
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

        if r.Method == "OPTIONS" {
            w.WriteHeader(http.StatusOK)
            return
        }

        if r.Method != http.MethodPost {
            http.Error(w, "Only POST method is allowed", http.StatusMethodNotAllowed)
            return
        }

        var req ServerRequest
        decoder := json.NewDecoder(r.Body)
        if err := decoder.Decode(&req); err != nil {
            http.Error(w, "Invalid JSON body", http.StatusBadRequest)
            return
        }
        defer r.Body.Close()

        // 処理の実行
        result, err := masker.Mask(req.Text, req.Config)
        if err != nil {
            http.Error(w, fmt.Sprintf("mask error: %v", err), http.StatusInternalServerError)
            return
        }

        // レスポンスの返却
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusOK)
        encoder := json.NewEncoder(w)
        if err := encoder.Encode(result); err != nil {
            log.Printf("failed to write response: %v", err)
        }
    })

    addr := fmt.Sprintf("127.0.0.1:%d", port)
    fmt.Printf("Starting Dentifier local server on http://%s\n", addr)
    log.Fatal(http.ListenAndServe(addr, nil))
}
