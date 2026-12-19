package traversal_test

import (
	"errors"
	"testing"

	qt "github.com/frankban/quicktest"
	"github.com/ipld/go-ipld-prime/datamodel"
	"github.com/ipld/go-ipld-prime/traversal"
)

var errBoom = errors.New("iterator failed")

type errMapNode struct{ datamodel.Node }

func (errMapNode) Kind() datamodel.Kind               { return datamodel.Kind_Map }
func (errMapNode) MapIterator() datamodel.MapIterator { return errMapIter{} }

type errMapIter struct{}

func (errMapIter) Next() (datamodel.Node, datamodel.Node, error) { return nil, nil, errBoom }
func (errMapIter) Done() bool                                    { return false }

type errListNode struct{ datamodel.Node }

func (errListNode) Kind() datamodel.Kind                 { return datamodel.Kind_List }
func (errListNode) ListIterator() datamodel.ListIterator { return errListIter{} }

type errListIter struct{}

func (errListIter) Next() (int64, datamodel.Node, error) { return 0, nil, errBoom }
func (errListIter) Done() bool                           { return false }

type singleMapNode struct {
	datamodel.Node
	val datamodel.Node
}

func (s singleMapNode) Kind() datamodel.Kind { return datamodel.Kind_Map }
func (s singleMapNode) MapIterator() datamodel.MapIterator {
	return &singleMapIter{val: s.val}
}

type singleMapIter struct {
	val  datamodel.Node
	done bool
}

func (i *singleMapIter) Next() (datamodel.Node, datamodel.Node, error) {
	i.done = true
	return nil, i.val, nil
}
func (i *singleMapIter) Done() bool { return i.done }

type singleListNode struct {
	datamodel.Node
	val datamodel.Node
}

func (s singleListNode) Kind() datamodel.Kind { return datamodel.Kind_List }
func (s singleListNode) ListIterator() datamodel.ListIterator {
	return &singleListIter{val: s.val}
}

type singleListIter struct {
	val  datamodel.Node
	done bool
}

func (i *singleListIter) Next() (int64, datamodel.Node, error) {
	i.done = true
	return 0, i.val, nil
}
func (i *singleListIter) Done() bool { return i.done }

func TestSelectLinksPropagatesNestedError(t *testing.T) {
	t.Run("nested map error inside map", func(t *testing.T) {
		_, err := traversal.SelectLinks(singleMapNode{val: errMapNode{}})
		qt.Assert(t, err, qt.ErrorIs, errBoom)
	})
	t.Run("nested list error inside list", func(t *testing.T) {
		_, err := traversal.SelectLinks(singleListNode{val: errListNode{}})
		qt.Assert(t, err, qt.ErrorIs, errBoom)
	})
}
