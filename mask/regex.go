package mask

import (
    "regexp"
)

type RegexRule struct {
    Pattern *regexp.Regexp
    Type    string
}

var rules []RegexRule

func init() {
    // 各種機密情報の正規表現ルールを定義します。
    rules = []RegexRule{
        // OpenAI API Key
        {Pattern: regexp.MustCompile(`\bsk-[a-zA-Z0-9]{30,48}\b`), Type: "API_KEY"},
        {Pattern: regexp.MustCompile(`\bsk-proj-[a-zA-Z0-9-_]{30,}\b`), Type: "API_KEY"},
        // Google API Key
        {Pattern: regexp.MustCompile(`\bAIzaSy[a-zA-Z0-9-_]{33}\b`), Type: "API_KEY"},
        // AWS Access Key ID
        {Pattern: regexp.MustCompile(`\b(AKIA|ASCA|ABIA|ACCA)[A-Z0-9]{16}\b`), Type: "API_KEY"},
        // GitHub Personal Access Token
        {Pattern: regexp.MustCompile(`\bghp_[a-zA-Z0-9]{36}\b`), Type: "API_KEY"},
        // Slack Token
        {Pattern: regexp.MustCompile(`\bxox[baprs]-[0-9a-zA-Z]{10,}\b`), Type: "API_KEY"},
        // Discord Token
        {Pattern: regexp.MustCompile(`\b[a-zA-Z0-9_-]{24}\.[a-zA-Z0-9_-]{6}\.[a-zA-Z0-9_-]{27,}\b`), Type: "API_KEY"},
        // 一般的な Key/Value 表記のシークレット (例: api_key = "xxxx")
        // クォーテーションで囲まれた16文字以上の英数字記号
        {Pattern: regexp.MustCompile(`(?i)(api_key|apikey|secret|password|passwd|token)\s*[:=]\s*["']([a-zA-Z0-9-_+=/]{16,})["']`), Type: "SECRET"},
        // Email
        {Pattern: regexp.MustCompile(`\b[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}\b`), Type: "EMAIL"},
        // 電話番号 (日本国内)
        {Pattern: regexp.MustCompile(`\b0[789]0-\d{4}-\d{4}\b`), Type: "PHONE"},
        {Pattern: regexp.MustCompile(`\b0\d-\d{4}-\d{4}\b`), Type: "PHONE"},
        {Pattern: regexp.MustCompile(`\b0\d{2}-\d{3}-\d{4}\b`), Type: "PHONE"},
        {Pattern: regexp.MustCompile(`\b0\d{3}-\d{2}-\d{4}\b`), Type: "PHONE"},
        {Pattern: regexp.MustCompile(`\b0\d{4}-\d{1}-\d{4}\b`), Type: "PHONE"},
        {Pattern: regexp.MustCompile(`\b0[789]0\d{8}\b`), Type: "PHONE"},
        // IPv4 アドレス
        {Pattern: regexp.MustCompile(`\b(?:[0-9]{1,3}\.){3}[0-9]{1,3}\b`), Type: "SECRET"},
    }
}

// detectRegex は正規表現ルールにマッチする機密情報を検出します。
func (m *Masker) detectRegex(text string) []Match {
    var matches []Match
    for _, rule := range rules {
        indices := rule.Pattern.FindAllStringSubmatchIndex(text, -1)
        for _, idxs := range indices {
            start := idxs[0]
            end := idxs[1]
            val := text[start:end]

            // サブマッチがある場合は、鍵の部分ではなく値の部分だけをマスク対象にする
            if len(idxs) >= 6 {
                // キャプチャグループ2つ (例: `(key) = "value"`) の場合の `value` の位置
                if idxs[4] != -1 && idxs[5] != -1 {
                    start = idxs[4]
                    end = idxs[5]
                    val = text[start:end]
                }
            } else if len(idxs) >= 4 {
                // キャプチャグループ1つの場合のそのグループの位置
                if idxs[2] != -1 && idxs[3] != -1 {
                    start = idxs[2]
                    end = idxs[3]
                    val = text[start:end]
                }
            }

            matches = append(matches, Match{
                Start: start,
                End:   end,
                Value: val,
                Type:  rule.Type,
            })
        }
    }
    return matches
}
