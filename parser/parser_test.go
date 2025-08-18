package parser

import (
	"testing"

	"github.com/cedmundo/SimpleSchema/lexer"
	"github.com/stretchr/testify/assert"
)

func TestParser_expect(t *testing.T) {
	cases := []struct {
		name        string
		source      string
		inputTokens []lexer.Token
		expectToken lexer.Token
		expectError error
		expectNext  lexer.TokenTag
	}{
		{
			name:        "read import keyword from single option",
			source:      "module",
			inputTokens: []lexer.Token{keywordModule},
			expectToken: lexer.Token{
				Tag:   lexer.TokenTagWord,
				Value: "module",
				Loc: lexer.Location{
					File: "read import keyword from single option",
					Row:  0,
					Col:  0,
				},
			},
			expectNext: lexer.TokenTagEOF,
		},
		{
			name:        "read import keyword from many options",
			source:      "module",
			inputTokens: []lexer.Token{keywordModule, keywordImport},
			expectToken: lexer.Token{
				Tag:   lexer.TokenTagWord,
				Value: "module",
				Loc: lexer.Location{
					File: "read import keyword from many options",
					Row:  0,
					Col:  0,
				},
			},
			expectNext: lexer.TokenTagEOF,
		},
		{
			name:        "read import keyword from many options with many types",
			source:      "module",
			inputTokens: []lexer.Token{openingPar, keywordModule},
			expectToken: lexer.Token{
				Tag:   lexer.TokenTagWord,
				Value: "module",
				Loc: lexer.Location{
					File: "read import keyword from many options with many types",
					Row:  0,
					Col:  0,
				},
			},
			expectNext: lexer.TokenTagEOF,
		},
		{
			name:        "do not consume a non-matched token",
			source:      "unknown",
			inputTokens: []lexer.Token{keywordModule},
			expectToken: lexer.Token{},
			expectError: ErrUnexpectedToken,
			expectNext:  lexer.TokenTagWord,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			p := NewFromString(tt.name, tt.source)
			actualToken, actualError := p.expect(tt.inputTokens...)
			if tt.expectError != nil {
				assert.ErrorIs(t, actualError, tt.expectError)
			} else {
				assert.NoError(t, actualError)
				assert.Equal(t, tt.expectToken, actualToken)
			}

			actualNext, err := p.lex.Read()
			assert.NoError(t, err)
			assert.Equal(t, tt.expectNext, actualNext.Tag)
		})
	}
}

func TestParser_checkAhead(t *testing.T) {
	p := NewFromString("TestParser_ahead", "type")

	err := p.checkAhead(dotPunct)
	assert.ErrorIs(t, err, ErrUnexpectedToken)

	err = p.checkAhead(keywordImport, keywordModule)
	assert.ErrorIs(t, err, ErrUnexpectedToken)

	err = p.checkAhead(keywordType)
	assert.NoError(t, err)

	// actually read it
	readToken, err := p.lex.Read()
	assert.NoError(t, err)
	assert.Equal(t, readToken.Tag, lexer.TokenTagWord)
	assert.Equal(t, readToken.Value, "type")
}
