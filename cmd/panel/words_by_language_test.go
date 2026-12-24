package main

import (
	"encoding/json"
	"reflect"
	"strings"

	"github.com/alicelik/celikpanel/internal/languages"
)

// bothWords are the English and the Turkish words.
func bothWords(words languages.Words) [2]string { return [2]string{words["en"], words["tr"]} }

// UnmarshalJSON reads a notice's words as the page does.
func (w *accountNoticeWords) UnmarshalJSON(raw []byte) error {
	var flat map[string]string
	if err := json.Unmarshal(raw, &flat); err != nil {
		return err
	}
	w.Title, w.Text = languages.Words{}, languages.Words{}
	for name, text := range flat {
		if language, ok := strings.CutPrefix(name, "title_"); ok {
			w.Title[language] = text
		} else if language, ok := strings.CutPrefix(name, "text_"); ok {
			w.Text[language] = text
		}
	}
	return nil
}

// alertLine is an alert's sentence in English and in Turkish.
func alertLine(item pendingAlertMail) (string, string) {
	words := alertWords(item)
	return words["en"], words["tr"]
}

// sameWords: two answers, their words included, are the same.
func sameWords(a, b any) bool { return reflect.DeepEqual(a, b) }
