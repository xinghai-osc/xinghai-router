package app

import (
	"bytes"
	"encoding/json"
)

type chatStreamState struct {
	id, model            string
	validChunk, finished bool
	mayHaveUsage         bool
	prefix, suffix       []byte
}

func (s *chatStreamState) observe(data []byte) {
	if s.matchesDelta(data) {
		return
	}
	s.prefix = s.prefix[:0]
	s.mayHaveUsage = mayHaveSSEUsage(data)
	var chunk struct {
		ID      string `json:"id"`
		Model   string `json:"model"`
		Choices []struct {
			FinishReason *string `json:"finish_reason"`
		} `json:"choices"`
	}
	if json.Unmarshal(data, &chunk) != nil {
		return
	}
	s.validChunk = true
	if chunk.ID != "" {
		s.id = chunk.ID
	}
	if chunk.Model != "" {
		s.model = chunk.Model
	}
	if len(chunk.Choices) > 0 && chunk.Choices[0].FinishReason != nil {
		s.finished = true
	}
	s.cacheDelta(data)
	if s.mayHaveUsage && len(s.prefix) > 0 {
		s.mayHaveUsage = mayHaveSSEUsage(s.prefix) || mayHaveSSEUsage(s.suffix)
	}
}

func (s *chatStreamState) matchesDelta(data []byte) bool {
	if len(s.prefix) == 0 || len(data) < len(s.prefix)+len(s.suffix)+2 ||
		!bytes.HasPrefix(data, s.prefix) || !bytes.HasSuffix(data, s.suffix) {
		return false
	}
	value := data[len(s.prefix) : len(data)-len(s.suffix)]
	if value[0] != '"' || value[len(value)-1] != '"' {
		return false
	}
	for _, c := range value[1 : len(value)-1] {
		if c == '\\' {
			return json.Valid(value)
		}
		if c == '"' || c < ' ' {
			return false
		}
	}
	return true
}

func (s *chatStreamState) cacheDelta(data []byte) {
	if len(data) > 1024 {
		return
	}
	_, value, ok := bytes.Cut(data, []byte(`"content":`))
	if !ok {
		_, value, _ = bytes.Cut(data, []byte(`"reasoning_content":`))
	}
	value = bytes.TrimLeft(value, " \t\r\n")
	if len(value) == 0 || value[0] != '"' {
		return
	}
	for i := 1; i < len(value); i++ {
		switch value[i] {
		case '\\':
			i++
		case '"':
			s.prefix = append(s.prefix, data[:len(data)-len(value)]...)
			s.suffix = append(s.suffix[:0], value[i+1:]...)
			return
		}
	}
}
