package parser

import (
	"errors"

	"github.com/cedmundo/SimpleSchema/lexer"
)

type Decl interface {
	decl()
}

// ModuleDecl a `module name meta {}` declaration
type ModuleDecl struct {
	Name lexer.Token
	Meta Meta
}

// ImportDecl a `import a.b.c meta {}` declaration
type ImportDecl struct {
	Path []lexer.Token
	Meta Meta
}

// TypeDecl a `type name shape meta {}` declaration
type TypeDecl struct {
	Name  lexer.Token
	Shape Expr
	Meta  Meta
}

// ProcDecl a `proc (recv) name(args) -> return_type meta {}` declaration
type ProcDecl struct {
	Receiver   *Binding
	Name       lexer.Token
	Params     []Binding
	ReturnType Expr
	Meta       Meta
}

var (
	// ErrWasExpectingModuleDecl returned when stream does not contain a module decl
	ErrWasExpectingModuleDecl = errors.New("was expecting a module declaration")

	// ErrWasExpectingImportDecl returned when stream does not contain a import decl
	ErrWasExpectingImportDecl = errors.New("was expecting a import declaration")

	// ErrWasExpectingTypeDecl returned when stream does not contain a type decl
	ErrWasExpectingTypeDecl = errors.New("was expecting a type declaration")

	// ErrWasExpectingReceiver returned when stream does not contain a receiver
	ErrWasExpectingReceiver = errors.New("was expecting a receiver")

	// ErrWasExpectingProcDecl returned when stream does not contain a proc decl
	ErrWasExpectingProcDecl = errors.New("was expecting a proc declaration")

	// ErrWasExpectingDecl returned when stream does not contain a declaration
	ErrWasExpectingDecl = errors.New("was expecting declaration")
)

func (ModuleDecl) decl() {}

func (ImportDecl) decl() {}

func (TypeDecl) decl() {}

func (ProcDecl) decl() {}

func (p *Parser) parseModuleDecl() (Decl, error) {
	_, err := p.expect(keywordModule)
	if err != nil && errors.Is(err, ErrUnexpectedToken) {
		return nil, ErrWasExpectingModuleDecl
	}

	name, err := p.expect(wordToken)
	if err != nil {
		return nil, err
	}

	meta, err := p.parseMeta()
	if err != nil && !errors.Is(err, ErrWasExpectingMeta) {
		return nil, err
	}

	return &ModuleDecl{Name: name, Meta: meta}, nil
}

func (p *Parser) parseImportDecl() (Decl, error) {
	_, err := p.expect(keywordImport)
	if err != nil && errors.Is(err, ErrUnexpectedToken) {
		return nil, ErrWasExpectingImportDecl
	}

	path := make([]lexer.Token, 0)
	for {
		name, err := p.expect(wordToken)
		if err != nil {
			return nil, err
		}

		path = append(path, name)
		_, err = p.expect(dotPunct)
		if err == nil {
			continue
		}

		break
	}

	meta, err := p.parseMeta()
	if err != nil && !errors.Is(err, ErrWasExpectingMeta) {
		return nil, err
	}

	return &ImportDecl{Path: path, Meta: meta}, nil
}

func (p *Parser) parseTypeDecl() (Decl, error) {
	_, err := p.expect(keywordType)
	if err != nil && errors.Is(err, ErrUnexpectedToken) {
		return nil, ErrWasExpectingTypeDecl
	}

	name, err := p.expect(wordToken)
	if err != nil {
		return nil, err
	}

	var shape Expr
	err = p.checkAhead(keywordMeta)
	if err != nil {
		shape, _ = p.parseExpr()
	}

	meta, err := p.parseMeta()
	if err != nil && !errors.Is(err, ErrWasExpectingMeta) {
		return nil, err
	}

	return &TypeDecl{Name: name, Shape: shape, Meta: meta}, nil
}

func (p *Parser) parseReceiver() (*Binding, error) {
	_, err := p.expect(openingPar)
	if err != nil && errors.Is(err, ErrUnexpectedToken) {
		return nil, ErrWasExpectingReceiver
	} else if err != nil {
		return nil, err
	}

	recv, err := p.parseBinding()
	if err != nil {
		return nil, err
	}

	_, err = p.expect(closingPar)
	if err != nil {
		return nil, err
	}

	return &recv, nil
}

func (p *Parser) parseSignature() ([]Binding, Expr, error) {
	_, err := p.expect(openingPar)
	if err != nil {
		return nil, nil, err
	}

	params := make([]Binding, 0)
	for {
		err = p.checkAhead(closingPar)
		if err == nil {
			break
		}

		binding, err := p.parseBinding()
		if err != nil {
			return nil, nil, err
		}

		params = append(params, binding)

		_, err = p.expect(commaPunct)
		if err == nil {
			continue
		}

		break
	}

	_, err = p.expect(closingPar)
	if err != nil {
		return nil, nil, err
	}

	_, err = p.expect(singleArrowPunct)
	if err != nil {
		return nil, nil, err
	}

	returnType, err := p.parseExpr()
	if err != nil {
		return nil, nil, err
	}

	return params, returnType, nil
}

func (p *Parser) parseProcDecl() (Decl, error) {
	_, err := p.expect(keywordProc)
	if err != nil && errors.Is(err, ErrUnexpectedToken) {
		return nil, ErrWasExpectingProcDecl
	}

	receiver, err := p.parseReceiver()
	if err != nil && !errors.Is(err, ErrWasExpectingReceiver) {
		return nil, err
	}

	name, err := p.expect(wordToken)
	if err != nil {
		return nil, err
	}

	params, returnType, err := p.parseSignature()
	if err != nil {
		return nil, err
	}

	meta, err := p.parseMeta()
	if err != nil && !errors.Is(err, ErrWasExpectingMeta) {
		return nil, err
	}

	return &ProcDecl{
		Receiver:   receiver,
		Name:       name,
		Params:     params,
		ReturnType: returnType,
		Meta:       meta,
	}, nil
}

func (p *Parser) parseDecl() (Decl, error) {
	var decl Decl
	var err error

	decl, err = p.parseModuleDecl()
	if err != nil && !errors.Is(err, ErrWasExpectingModuleDecl) {
		return nil, err
	} else if err == nil {
		return decl, nil
	}

	decl, err = p.parseImportDecl()
	if err != nil && !errors.Is(err, ErrWasExpectingImportDecl) {
		return nil, err
	} else if err == nil {
		return decl, nil
	}

	decl, err = p.parseTypeDecl()
	if err != nil && !errors.Is(err, ErrWasExpectingTypeDecl) {
		return nil, err
	} else if err == nil {
		return decl, nil
	}

	decl, err = p.parseProcDecl()
	if err != nil && !errors.Is(err, ErrWasExpectingProcDecl) {
		return nil, err
	} else if err == nil {
		return decl, nil
	}

	return nil, ErrWasExpectingDecl
}

func (p *Parser) parseRootBlock() ([]Decl, error) {
	decls := make([]Decl, 0)

	_, _ = p.expect(eolToken)
	for {
		err := p.checkAhead(eofToken)
		if err == nil {
			break
		}

		decl, err := p.parseDecl()
		if err != nil {
			return nil, err
		}

		decls = append(decls, decl)
		_, err = p.expect(eolToken)
		if err == nil {
			continue
		}

		break
	}

	_, err := p.expect(eofToken)
	if err != nil {
		return nil, err
	}

	return decls, nil
}
