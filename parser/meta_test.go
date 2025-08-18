package parser

import (
	"testing"

	"github.com/cedmundo/SimpleSchema/lexer"
	"github.com/stretchr/testify/assert"
)

func TestParser_parseMeta(t *testing.T) {
	cases := []struct {
		name     string
		source   string
		wantMeta Meta
		wantErr  error
	}{
		{
			name:   "sucessfully parses single-line meta",
			source: "meta m()",
			wantMeta: &MetaCall{
				Base: &IdentExpr{
					Value: lexer.Token{
						Tag:   lexer.TokenTagWord,
						Value: "m",
						Loc:   lexer.Location{Col: 5},
					},
				},
				Args: []Expr{},
			},
		},
		{
			name:     "sucessfully parses empty block meta",
			source:   "meta {}",
			wantMeta: MetaBlock{},
		},
		{
			name:   "sucessfully parses block meta with single call",
			source: "meta { m() }",
			wantMeta: MetaBlock{
				&MetaCall{
					Base: &IdentExpr{
						Value: lexer.Token{
							Tag:   lexer.TokenTagWord,
							Value: "m",
							Loc:   lexer.Location{Col: 7},
						},
					},
					Args: []Expr{},
				},
			},
		},
		{
			name:   "sucessfully parses block meta with multiple calls",
			source: "meta { m(); n(); }",
			wantMeta: MetaBlock{
				&MetaCall{
					Base: &IdentExpr{
						Value: lexer.Token{
							Tag:   lexer.TokenTagWord,
							Value: "m",
							Loc:   lexer.Location{Col: 7},
						},
					},
					Args: []Expr{},
				},
				&MetaCall{
					Base: &IdentExpr{
						Value: lexer.Token{
							Tag:   lexer.TokenTagWord,
							Value: "n",
							Loc:   lexer.Location{Col: 12},
						},
					},
					Args: []Expr{},
				},
			},
		},
		{
			name:    "fails to parse meta without block or call",
			source:  "meta",
			wantErr: ErrWasExpectingAtom,
		},
		{
			name:    "fails to parse meta with invalid call",
			source:  "meta m(",
			wantErr: ErrWasExpectingAtom,
		},
		{
			name:    "fails to parse meta with non-closed block",
			source:  "meta { a()",
			wantErr: ErrUnclosedBlock,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			p := NewFromString("", tt.source)
			actualMeta, actualErr := p.parseMeta()
			if tt.wantErr != nil {
				assert.ErrorIs(t, actualErr, tt.wantErr)
			} else {
				assert.NoError(t, actualErr)
				assert.Equal(t, tt.wantMeta, actualMeta)
			}
		})
	}
}
