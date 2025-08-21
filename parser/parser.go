package parser

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/cedmundo/SimpleSchema/lexer"
)

// Parser handles the expression and declaration parsing
type Parser struct {
	lex *lexer.Lexer
}

// SourceUnit is a file containing definitions
type SourceUnit struct {
	Decls []Decl
}

var (
	// ErrUnexpectedToken returned after the next token in stream does not match certain rules
	ErrUnexpectedToken = errors.New("unexpected token")

	keywordModule  = lexer.Token{Tag: lexer.TokenTagWord, Value: "module"}
	keywordImport  = lexer.Token{Tag: lexer.TokenTagWord, Value: "import"}
	keywordExtern  = lexer.Token{Tag: lexer.TokenTagWord, Value: "extern"}
	keywordMeta    = lexer.Token{Tag: lexer.TokenTagWord, Value: "meta"}
	keywordType    = lexer.Token{Tag: lexer.TokenTagWord, Value: "type"}
	keywordProc    = lexer.Token{Tag: lexer.TokenTagWord, Value: "proc"}
	keywordIn      = lexer.Token{Tag: lexer.TokenTagWord, Value: "in"}
	keywordOut     = lexer.Token{Tag: lexer.TokenTagWord, Value: "out"}
	keywordRecord  = lexer.Token{Tag: lexer.TokenTagWord, Value: "record"}
	keywordVariant = lexer.Token{Tag: lexer.TokenTagWord, Value: "variant"}

	openingPar = lexer.Token{Tag: lexer.TokenTagPunct, Value: "("}
	closingPar = lexer.Token{Tag: lexer.TokenTagPunct, Value: ")"}
	openingSBR = lexer.Token{Tag: lexer.TokenTagPunct, Value: "["}
	closingSBR = lexer.Token{Tag: lexer.TokenTagPunct, Value: "]"}
	openingCBR = lexer.Token{Tag: lexer.TokenTagPunct, Value: "{"}
	closingCBR = lexer.Token{Tag: lexer.TokenTagPunct, Value: "}"}

	dotPunct         = lexer.Token{Tag: lexer.TokenTagPunct, Value: "."}
	commaPunct       = lexer.Token{Tag: lexer.TokenTagPunct, Value: ","}
	colonPunct       = lexer.Token{Tag: lexer.TokenTagPunct, Value: ":"}
	asteriskPunct    = lexer.Token{Tag: lexer.TokenTagPunct, Value: "*"}
	singleEqualPunct = lexer.Token{Tag: lexer.TokenTagPunct, Value: "="}
	singleArrowPunct = lexer.Token{Tag: lexer.TokenTagPunct, Value: "->"}

	eolToken  = lexer.Token{Tag: lexer.TokenTagEOL}
	eofToken  = lexer.Token{Tag: lexer.TokenTagEOF}
	wordToken = lexer.Token{Tag: lexer.TokenTagWord}
)

func New(filename string, content io.RuneReader) *Parser {
	return &Parser{lexer.New(filename, content)}
}

func NewFromString(filename, content string) *Parser {
	return New(filename, strings.NewReader(content))
}

func (p *Parser) expect(expectedTokens ...lexer.Token) (lexer.Token, error) {
	var token lexer.Token
	var err error

	for {
		token, err = p.lex.Read()
		if err != nil {
			return token, err
		}

		if token.Tag == lexer.TokenTagComment {
			continue
		}

		break
	}

	options := strings.Builder{}
	for _, expectedToken := range expectedTokens {
		options.WriteString(expectedToken.String())
		options.WriteString(", ")

		if token.Tag != expectedToken.Tag {
			continue
		}

		if expectedToken.Value == "" ||
			(expectedToken.Value != "" &&
				token.Value == expectedToken.Value) {
			return token, nil
		}
	}

	err = p.lex.Unread(token)
	if err != nil {
		return token, err
	}

	return lexer.Token{}, fmt.Errorf("%w: was expecting %sbut found %s",
		ErrUnexpectedToken, options.String(), token.String())
}

func (p *Parser) checkAhead(expectedTokens ...lexer.Token) error {
	token, err := p.expect(expectedTokens...)
	if err != nil {
		return err
	}

	return p.lex.Unread(token)
}

func (p *Parser) ParseFile() (*SourceUnit, error) {
	decls, err := p.parseRootBlock()
	if err != nil {
		return nil, err
	}

	return &SourceUnit{Decls: decls}, nil
}
