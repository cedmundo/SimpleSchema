package parser

import (
	"testing"

	"github.com/cedmundo/SimpleSchema/lexer"
	"github.com/stretchr/testify/assert"
)

func TestParser_parseBinding(t *testing.T) {
	cases := []struct {
		name        string
		source      string
		wantBinding Binding
		wantErr     error
	}{
		{
			name:   "successfully parses binding with only name",
			source: "example",
			wantBinding: Binding{
				Name: lexer.Token{
					Tag:   lexer.TokenTagWord,
					Value: "example",
					Loc:   lexer.Location{Col: 0},
				},
			},
		},
		{
			name:   "successfully parses binding with name-type",
			source: "example: sint32",
			wantBinding: Binding{
				Name: lexer.Token{
					Tag:   lexer.TokenTagWord,
					Value: "example",
					Loc:   lexer.Location{Col: 0},
				},
				Type: &IdentExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "sint32",
						Loc:   lexer.Location{Col: 9},
					},
				},
			},
		},
		{
			name:   "successfully parses binding with name-type-value",
			source: "example: sint32 = 10",
			wantBinding: Binding{
				Name: lexer.Token{
					Tag:   lexer.TokenTagWord,
					Value: "example",
					Loc:   lexer.Location{Col: 0},
				},
				Type: &IdentExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "sint32",
						Loc:   lexer.Location{Col: 9},
					},
				},
				Value: &LiteralExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagDecInt,
						Value: "10",
						Loc:   lexer.Location{Col: 18},
					},
				},
			},
		},
		{
			name:   "successfully parses binding with name and meta",
			source: "example meta m()",
			wantBinding: Binding{
				Name: lexer.Token{
					Tag:   lexer.TokenTagWord,
					Value: "example",
					Loc:   lexer.Location{Col: 0},
				},
				Meta: &MetaCall{
					Base: &IdentExpr{
						Value: lexer.Token{
							Tag:   lexer.TokenTagWord,
							Value: "m",
							Loc:   lexer.Location{Col: 13},
						},
					},
					Args: []Expr{},
				},
			},
		},
		{
			name:   "successfully parses binding with name-type and meta",
			source: "example: sint32 meta m()",
			wantBinding: Binding{
				Name: lexer.Token{
					Tag:   lexer.TokenTagWord,
					Value: "example",
					Loc:   lexer.Location{Col: 0},
				},
				Type: &IdentExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "sint32",
						Loc:   lexer.Location{Col: 9},
					},
				},
				Meta: &MetaCall{
					Base: &IdentExpr{
						Value: lexer.Token{
							Tag:   lexer.TokenTagWord,
							Value: "m",
							Loc:   lexer.Location{Col: 21},
						},
					},
					Args: []Expr{},
				},
			},
		},
		{
			name:   "successfully parses binding with name-type-value and meta",
			source: "example: sint32 = 10 meta m()",
			wantBinding: Binding{
				Name: lexer.Token{
					Tag:   lexer.TokenTagWord,
					Value: "example",
					Loc:   lexer.Location{Col: 0},
				},
				Type: &IdentExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "sint32",
						Loc:   lexer.Location{Col: 9},
					},
				},
				Value: &LiteralExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagDecInt,
						Value: "10",
						Loc:   lexer.Location{Col: 18},
					},
				},
				Meta: &MetaCall{
					Base: &IdentExpr{
						Value: lexer.Token{
							Tag:   lexer.TokenTagWord,
							Value: "m",
							Loc:   lexer.Location{Col: 26},
						},
					},
					Args: []Expr{},
				},
			},
		},
		{
			name:    "fails to parse field without name",
			source:  ": sint32",
			wantErr: ErrWasExpectingBinding,
		},
		{
			name:    "fails to parse field without type",
			source:  "example:",
			wantErr: ErrWasExpectingAtom,
		},
		{
			name:    "fails to parse field without value",
			source:  "example:sint32=",
			wantErr: ErrWasExpectingAtom,
		},
		{
			name:    "fails to parse field without meta",
			source:  "example:sint32=1 meta",
			wantErr: ErrWasExpectingAtom,
		},
		{
			name:    "fails to parse field with invalid meta",
			source:  "example:sint32=1 meta a(",
			wantErr: ErrWasExpectingAtom,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			p := NewFromString("", tt.source)
			actualBinding, actualErr := p.parseBinding()
			if tt.wantErr != nil {
				assert.ErrorIs(t, actualErr, tt.wantErr)
			} else {
				assert.NoError(t, actualErr)
				assert.Equal(t, tt.wantBinding, actualBinding)
			}
		})
	}
}
