package main

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// alpha.159: a file larger than the file manager's Upload takes. A file
// between the Agent's 10 MiB and about 12 MiB ended in the generic internal
// error, a larger one (over the 16 MiB body cap once base64-encoded) in the
// "request could not be used / name" error. Both now get one answer: the
// file is larger than the Upload button takes (10 MB); upload it over SFTP.
// The Agent is not asked.
// Yükle düğmesinin aldığından büyük dosya: tek, açık yanıt; Agent'a sorulmaz.
func TestFileManagerUploadTooLargeSaysTheLimitAndSFTP(t *testing.T) {
	scope := domainFileScope{SubscriptionID: 7, DomainID: 1, Root: "/site"}
	for _, tc := range []struct {
		name  string
		bytes int
	}{
		{name: "over the Agent's limit, under the body cap", bytes: 11 << 20},
		{name: "over the body cap", bytes: 13 << 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// An Agent that would answer an upload with a raw error: it must not be reached.
			agentPanel := newFileAnswerTestPanel(t, &fileAnswerTestAgent{answer: "invalid argument"})
			content := base64.StdEncoding.EncodeToString(make([]byte, tc.bytes))
			body := `{"action":"upload","file_name":"big.bin","content":"` + content + `"}`
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/api/v1/domains/1/files", strings.NewReader(body))
			agentPanel.handleFileAction(recorder, request, "", scope)
			if recorder.Code != http.StatusRequestEntityTooLarge {
				t.Fatalf("status = %d, want 413; body=%.300q", recorder.Code, recorder.Body.String())
			}
			var answer apiErrorBody
			if err := json.Unmarshal(recorder.Body.Bytes(), &answer); err != nil {
				t.Fatalf("decode %.300q: %v", recorder.Body.String(), err)
			}
			if answer.Code != errCodeFileTooLarge || !strings.Contains(answer.Error, "10 MB") || !strings.Contains(answer.Error, "SFTP") {
				t.Fatalf("answer = %+v, want %s naming 10 MB and SFTP", answer, errCodeFileTooLarge)
			}
		})
	}
}
