package parser

import "errors"

// Meta is anything that can annotate a decl or binding
type Meta interface {
	meta()
}

type MetaCall struct {
	Base Expr
	Args []Expr
}

type MetaBlock []Meta

var (
	// ErrWasExpectingMeta returned then parse meta does not found 'meta'
	ErrWasExpectingMeta = errors.New("was expecting meta")

	// ErrWasExpectingBlock returned when stream does not contain a block
	ErrWasExpectingBlock = errors.New("was expecting a block")
)

func (MetaCall) meta() {}

func (MetaBlock) meta() {}

func (p *Parser) parseMetaCall() (*MetaCall, error) {
	base, err := p.parseAtomExpr()
	if err != nil {
		return nil, err
	}

	args, err := p.parseSuffixCall()
	if err != nil {
		return nil, err
	}

	return &MetaCall{Base: base, Args: args}, nil
}

func (p *Parser) parseMetaBlock() (Meta, error) {
	_, err := p.expect(openingCBR)
	if err != nil {
		return nil, ErrWasExpectingBlock
	}

	_, err = p.expect(eolToken)
	if err != nil && !errors.Is(err, ErrUnexpectedToken) {
		return nil, err
	}

	metas := make([]Meta, 0)
	for {
		err = p.checkAhead(closingCBR)
		if err == nil {
			break
		}

		expr, err := p.parseMetaCall()
		if err != nil {
			return nil, err
		}

		metas = append(metas, expr)

		_, err = p.expect(eolToken)
		if err == nil {
			continue
		}

		break
	}

	_, err = p.expect(closingCBR)
	if err != nil {
		return nil, ErrUnclosedBlock
	}

	return MetaBlock(metas), nil
}

func (p *Parser) parseMeta() (Meta, error) {
	_, err := p.expect(keywordMeta)
	if err != nil && errors.Is(err, ErrUnexpectedToken) {
		return nil, ErrWasExpectingMeta
	} else if err != nil {
		return nil, err
	}

	block, err := p.parseMetaBlock()
	if err != nil && !errors.Is(err, ErrWasExpectingBlock) {
		return nil, err
	} else if err == nil {
		return block, nil
	}

	return p.parseMetaCall()
}
