package lexer_test

import (
	"testing"

	"github.com/cedmundo/SimpleSchema/lexer"
	"github.com/stretchr/testify/require"
)

func TestLexer_SingleScans(t *testing.T) {
	cases := []struct {
		name           string
		input          string
		expectedTokens []lexer.Token
		expectedError  error
	}{
		{
			name:  "lex EOF",
			input: "",
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:  "lex spaces",
			input: "    ",
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:  "lex new lines",
			input: "  \n",
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagEOL},
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:  "comments",
			input: "# a comment\n",
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagComment, Value: "# a comment"},
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:  "lex int zero",
			input: "0",
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagDecInt, Value: "0"},
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:  "lex dec int",
			input: "123",
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagDecInt, Value: "123"},
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:  "lex bin int",
			input: "0b1010",
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagBinInt, Value: "1010"},
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:  "lex oct int",
			input: "0o766",
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagOctInt, Value: "766"},
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:  "lex hex int",
			input: "0xF0F0",
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagHexInt, Value: "F0F0"},
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:  "lex float one",
			input: "1.0",
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagFloat, Value: "1.0"},
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:  "lex float zero",
			input: "0.0",
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagFloat, Value: "0.0"},
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:  "lex float with exp",
			input: "1.0e5",
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagFloat, Value: "1.0e5"},
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:  "lex float with neg exp",
			input: "1.0e-5",
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagFloat, Value: "1.0e-5"},
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:  "lex float with pos exp",
			input: "1.0e+5",
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagFloat, Value: "1.0e+5"},
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:  "lex int with exp",
			input: "1e4",
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagDecInt, Value: "1e4"},
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:          "lex malformed float",
			input:         "1..3",
			expectedError: lexer.ErrMalformedFloatLiteral,
		},
		{
			name:          "lex malformed exp",
			input:         "1.0e",
			expectedError: lexer.ErrMalformedFloatLiteral,
		},
		{
			name:          "lex malformed float with invalid base",
			input:         "0x1.2",
			expectedError: lexer.ErrMalformedFloatLiteral,
		},
		{
			name:  "lex empty string",
			input: "\"\"",
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagString, Value: ""},
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:  "lex non-empty string",
			input: "\"hello\"",
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagString, Value: "hello"},
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:  "lex escaped string",
			input: `"\tTABS"`,
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagString, Value: "\tTABS"},
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:  "lex byte-escaped string",
			input: `"\xC0"`,
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagString, Value: "\xC0"},
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:  "lex unicode-escaped string",
			input: `"\u3071"`,
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagString, Value: "\u3071"},
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:  "lex large unicode-escaped string",
			input: `"\U0001F617"`,
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagString, Value: "\U0001F617"},
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:  "lex consecutive escape sequences",
			input: `"\n\t\x41\u3071\\"`,
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagString, Value: "\n\tA\u3071\\"},
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:  "lex escape followed by escaped quote",
			input: `"\t\""`,
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagString, Value: "\t\""},
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:          "lex string broken by new line",
			input:         "\"a\nb\"",
			expectedError: lexer.ErrUnterminatedStringLiteral,
		},
		{
			name:          "lex unterminated string",
			input:         `"a`,
			expectedError: lexer.ErrUnterminatedStringLiteral,
		},
		{
			name:          "lex invalid escape sequence",
			input:         `"\M"`,
			expectedError: lexer.ErrMalformedEscapeSequence,
		},
		{
			name:          "lex malformed escape sequence",
			input:         `"\xNO"`,
			expectedError: lexer.ErrMalformedEscapeSequence,
		},
		{
			name:  "lex word",
			input: `_hello_world_10`,
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagWord, Value: "_hello_world_10"},
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:  "lex punct",
			input: `:=`,
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagPunct, Value: ":="},
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:  "lex punct with juxtaposition",
			input: `+(`,
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagPunct, Value: "+"},
				{Tag: lexer.TokenTagPunct, Value: "("},
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:  "lex single character word",
			input: `a+`,
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagWord, Value: "a"},
				{Tag: lexer.TokenTagPunct, Value: "+"},
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:  "lex three consecutive words",
			input: `a b c`,
			expectedTokens: []lexer.Token{
				{Tag: lexer.TokenTagWord, Value: "a"},
				{Tag: lexer.TokenTagWord, Value: "b"},
				{Tag: lexer.TokenTagWord, Value: "c"},
				{Tag: lexer.TokenTagEOF},
			},
		},
		{
			name:          "lex unknown symbol",
			input:         `°`,
			expectedError: lexer.ErrInvalidCharacter,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			lex := lexer.NewFromString(tt.name, tt.input)
			if tt.expectedError != nil {
				var err error
				for {
					var token lexer.Token
					token, err = lex.Read()
					if err != nil || token.Tag == lexer.TokenTagEOF {
						break
					}
				}

				require.ErrorIs(t, err, tt.expectedError)
				return
			}

			for _, expectedToken := range tt.expectedTokens {
				actualToken, err := lex.Read()
				require.NoError(t, err)
				require.Equal(t, expectedToken, actualToken)
			}

		})
	}
}

func TestLexer_TestSkipEOL(t *testing.T) {
	input := "example\nignoring\nEOLs"
	lex := lexer.NewFromString("test", input)

	token, err := lex.Read()
	require.NoError(t, err)
	require.Equal(t, lexer.Token{
		Tag:   lexer.TokenTagWord,
		Value: "example",
	}, token)

	lex.PushGroup()

	token, err = lex.Read()
	require.NoError(t, err)
	require.Equal(t, lexer.Token{
		Tag:   lexer.TokenTagWord,
		Value: "ignoring",
	}, token)

	err = lex.PopGroup()
	require.NoError(t, err)

	token, err = lex.Read()
	require.NoError(t, err)
	require.Equal(t, lexer.Token{
		Tag:   lexer.TokenTagEOL,
		Value: "",
	}, token)

	token, err = lex.Read()
	require.NoError(t, err)
	require.Equal(t, lexer.Token{
		Tag:   lexer.TokenTagWord,
		Value: "EOLs",
	}, token)
}
