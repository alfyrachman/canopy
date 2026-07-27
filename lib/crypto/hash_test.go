package crypto

import (
	"crypto/rand"
	"encoding/hex"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestHashAndString(t *testing.T) {
	// generate arbitrary data
	msg := make([]byte, 100)
	_, err := rand.Read(msg)
	require.NoError(t, err)
	// hash the data using the hasher
	hasher := Hasher()
	_, err = hasher.Write(msg)
	require.NoError(t, err)
	byHasher := hasher.Sum(nil)
	// hash the data directly
	hash := Hash(msg)
	// check equivalence
	require.Equal(t, hash, byHasher)
	// ensure size is correct
	require.Len(t, hash, HashSize)
	// validate string
	require.Equal(t, hex.EncodeToString(hash), HashString(msg))
}

func TestShortHashAndString(t *testing.T) {
	// generate arbitrary data
	msg := make([]byte, 100)
	_, err := rand.Read(msg)
	require.NoError(t, err)
	// the short hash is the truncated hash
	shortHash := ShortHash(msg)
	require.Len(t, shortHash, 20)
	require.Equal(t, Hash(msg)[:20], shortHash)
	// validate string
	require.Equal(t, hex.EncodeToString(shortHash), ShortHashString(msg))
}

func TestMerkleTreeEmpty(t *testing.T) {
	// an empty list yields an empty root and store
	root, store, err := MerkleTree(nil)
	require.NoError(t, err)
	require.Empty(t, root)
	require.Empty(t, store)
}

func TestMerkleTreeSingleItem(t *testing.T) {
	// with a single item the root is the hash of the item
	item := []byte("a")
	root, store, err := MerkleTree([][]byte{item})
	require.NoError(t, err)
	require.Equal(t, Hash(item), root)
	require.Equal(t, Hash(item), store[0])
}

func TestMerkleTreeBalanced(t *testing.T) {
	// a power of two number of items produces a fully balanced tree
	items := [][]byte{[]byte("a"), []byte("b"), []byte("c"), []byte("d")}
	root, store, err := MerkleTree(items)
	require.NoError(t, err)
	// the store holds 2*nextPowerOfTwo(len(items))-1 entries
	require.Len(t, store, 7)
	// the leaves are the hashes of the items
	for i, item := range items {
		require.Equal(t, Hash(item), store[i])
	}
	// the parents are the hash of the concatenated children
	left, right := Hash(append(Hash(items[0]), Hash(items[1])...)), Hash(append(Hash(items[2]), Hash(items[3])...))
	require.Equal(t, left, store[4])
	require.Equal(t, right, store[5])
	require.Equal(t, Hash(append(left, right...)), root)
	require.Equal(t, root, store[len(store)-1])
}

func TestMerkleTreeUnbalanced(t *testing.T) {
	// an odd number of items duplicates the lone leaf into its parent
	items := [][]byte{[]byte("a"), []byte("b"), []byte("c")}
	root, store, err := MerkleTree(items)
	require.NoError(t, err)
	require.Len(t, store, 7)
	// the missing leaf remains nil
	require.Nil(t, store[3])
	left, right := Hash(append(Hash(items[0]), Hash(items[1])...)), Hash(append(Hash(items[2]), Hash(items[2])...))
	require.Equal(t, left, store[4])
	require.Equal(t, right, store[5])
	require.Equal(t, Hash(append(left, right...)), root)
}

func TestMerkleTreeIsOrderDependent(t *testing.T) {
	// re-ordering the items changes the root
	a, _, err := MerkleTree([][]byte{[]byte("a"), []byte("b")})
	require.NoError(t, err)
	b, _, err := MerkleTree([][]byte{[]byte("b"), []byte("a")})
	require.NoError(t, err)
	require.NotEqual(t, a, b)
}

func TestNextPowerOfTwo(t *testing.T) {
	for input, expected := range map[int]int{1: 1, 2: 2, 3: 4, 4: 4, 5: 8, 100: 128, 1024: 1024} {
		require.Equal(t, expected, nextPowerOfTwo(input))
	}
}

func TestConcat(t *testing.T) {
	a, b := []byte("foo"), []byte("bar")
	got := concat(a, b)
	require.Equal(t, []byte("foobar"), got)
	// the inputs are not mutated nor aliased by the output
	got[0] = 'x'
	require.Equal(t, []byte("foo"), a)
	require.Equal(t, []byte("bar"), b)
	// empty inputs are handled
	require.Empty(t, concat(nil, nil))
}
