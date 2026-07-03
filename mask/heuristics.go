package mask

import (
    "github.com/ikawaha/kagome/v2/tokenizer"
)

// detectHeuristics は、敬称や接尾辞から名詞を人名や組織名として補正検出します。
func (m *Masker) detectHeuristics(text string) []Match {
    if m.t == nil {
        // 通常は detectKagome で初期化されますが、未初期化の場合は一時的に作成します。
        return nil
    }
    
    tokens := m.t.Tokenize(text)
    var matches []Match

    // 人名と判断する手がかりとなる敬称
    honorifics := map[string]bool{
        "さん": true, "様": true, "さま": true, "君": true, "くん": true,
        "ちゃん": true, "氏": true, "殿": true, "先生": true, "代表": true,
        "社長": true, "部長": true, "課長": true, "係長": true,
    }

    // 組織名と判断する手がかりとなる接尾辞・接頭辞
    orgAffixes := map[string]bool{
        "株式会社":     true,
        "合同会社":     true,
        "有限会社":     true,
        "合資会社":     true,
        "合名会社":     true,
        "一般社団法人":   true,
        "一般財団法人":   true,
        "公益社団法人":   true,
        "公益財団法人":   true,
        "特定非営利活動法人": true,
        "NPO法人":    true,
    }

    for i := 0; i < len(tokens); i++ {
        token := tokens[i]
        if token.Class == tokenizer.DUMMY {
            continue
        }

        // 1. 敬称による人名の補正検出
        // 次のトークンが敬称の場合、現在のトークン（および前に連続する名詞）を人名とみなす
        if i+1 < len(tokens) {
            nextToken := tokens[i+1]
            if honorifics[nextToken.Surface] {
                startIdx := token.Start
                
                // 名詞や記号が前に連続している場合は遡って結合する
                j := i
                for j > 0 {
                    prevToken := tokens[j-1]
                    if prevToken.Class != tokenizer.DUMMY && 
                        (prevToken.Features()[0] == "名詞" || prevToken.Features()[0] == "記号") && 
                        prevToken.Surface != "、" && prevToken.Surface != "。" {
                        startIdx = prevToken.Start
                        j--
                    } else {
                        break
                    }
                }
                
                byteStart, byteEnd := runeToByteIndex(text, startIdx, token.End)
                matches = append(matches, Match{
                    Start: byteStart,
                    End:   byteEnd,
                    Value: text[byteStart:byteEnd],
                    Type:  "NAME",
                })
            }
        }

        // 2. 接尾辞による組織名の補正検出（例: 「AIクリエイティブ株式会社」）
        if i+1 < len(tokens) {
            nextToken := tokens[i+1]
            if orgAffixes[nextToken.Surface] {
                startIdx := token.Start
                
                // 名詞が前に連続している場合は遡って結合する
                j := i
                for j > 0 {
                    prevToken := tokens[j-1]
                    if prevToken.Class != tokenizer.DUMMY && prevToken.Features()[0] == "名詞" {
                        startIdx = prevToken.Start
                        j--
                    } else {
                        break
                    }
                }
                
                byteStart, byteEnd := runeToByteIndex(text, startIdx, nextToken.End)
                matches = append(matches, Match{
                    Start: byteStart,
                    End:   byteEnd,
                    Value: text[byteStart:byteEnd],
                    Type:  "ORGANIZATION",
                })
            }
        }

        // 3. 接頭辞による組織名の補正検出（例: 「株式会社AIクリエイティブ」）
        if orgAffixes[token.Surface] {
            if i+1 < len(tokens) {
                nextToken := tokens[i+1]
                if nextToken.Class != tokenizer.DUMMY && nextToken.Features()[0] == "名詞" {
                    endIdx := nextToken.End
                    
                    // 名詞が後ろに連続している場合は結合する
                    j := i + 1
                    for j+1 < len(tokens) {
                        nextNextToken := tokens[j+1]
                        if nextNextToken.Class != tokenizer.DUMMY && nextNextToken.Features()[0] == "名詞" {
                            endIdx = nextNextToken.End
                            j++
                        } else {
                            break
                        }
                    }
                    
                    byteStart, byteEnd := runeToByteIndex(text, token.Start, endIdx)
                    matches = append(matches, Match{
                        Start: byteStart,
                        End:   byteEnd,
                        Value: text[byteStart:byteEnd],
                        Type:  "ORGANIZATION",
                    })
                    // スキャン位置を進める
                    i = j
                }
            }
        }
    }

    return matches
}
