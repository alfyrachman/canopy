package crypto

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	ethCrypto "github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

func TestEthSECP256K1Bytes(t *testing.T) {
	// private key testing
	privateKey, err := NewETHSECP256K1PrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	privKeyBz := privateKey.Bytes()
	privateKey2, err := BytesToSECP256K1Private(privKeyBz)
	require.NoError(t, err)
	if !privateKey.Equals(privateKey2) {
		t.Fatalf("wanted %s, got %s", privateKey, privateKey2)
	}
	// public key testing
	pubKey := privateKey.PublicKey()
	pubKeyBz := pubKey.Bytes()
	fmt.Println(len(pubKeyBz), hex.EncodeToString(pubKeyBz))
	pubKey2, err := BytesToEthSECP256K1Public(pubKeyBz)
	require.NoError(t, err)
	if !pubKey.Equals(pubKey2) {
		t.Fatalf("wanted %s got %s", pubKey, pubKey2)
	}
	// address testing
	address := pubKey.Address()
	addressBz := address.Bytes()
	address2 := NewAddressFromBytes(addressBz)
	if !address.Equals(address2) {
		t.Fatalf("wanted %s got %s", address, address2)
	}
}

func TestEthSECP256K1SignAndVerify(t *testing.T) {
	// create the private key
	pk, err := NewETHSECP256K1PrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	// get the public key paired with the private key
	pubKey := pk.PublicKey()
	// create a random 100 byte message to sign
	msg := make([]byte, 100)
	if _, err = rand.Read(msg); err != nil {
		t.Fatal(err)
	}
	// sign the message using the private key
	signature := pk.Sign(msg)
	if !pubKey.VerifyBytes(msg, signature) {
		t.Fatal("verify bytes failed")
	}
	// create a new random 100 byte message
	msg = make([]byte, 100)
	if _, err = rand.Read(msg); err != nil {
		t.Fatal(err)
	}
	// ensure the verification fails
	if pubKey.VerifyBytes(msg, signature) {
		t.Fatal("verify bytes succeeded")
	}
}

func TestBytesToEthSECP256K1Private(t *testing.T) {
	// create a private key and convert it to and from bytes
	expected, err := NewETHSECP256K1PrivateKey()
	require.NoError(t, err)
	got, err := BytesToEthSECP256K1Private(expected.Bytes())
	require.NoError(t, err)
	require.True(t, expected.Equals(got))
	// the public key pair is preserved
	require.True(t, expected.PublicKey().Equals(got.PublicKey()))
	// an invalid private key size is rejected
	_, err = BytesToEthSECP256K1Private([]byte("not-a-private-key"))
	require.Error(t, err)
}

func TestBytesToEthSECP256K1PublicInvalid(t *testing.T) {
	// a public key that isn't a valid curve point is rejected
	_, err := BytesToEthSECP256K1Public(make([]byte, ETHSECP256K1PubKeySize))
	require.Error(t, err)
}

func TestEthSECP256K1PublicKeyJSON(t *testing.T) {
	privateKey, err := NewETHSECP256K1PrivateKey()
	require.NoError(t, err)
	expected := privateKey.PublicKey()
	// marshal the public key to json
	jsonBytes, err := json.Marshal(expected)
	require.NoError(t, err)
	// the json is the quoted hex string representation
	require.JSONEq(t, fmt.Sprintf("%q", expected.String()), string(jsonBytes))
	// unmarshal the json back into a public key
	got := new(ETHSECP256K1PublicKey)
	require.NoError(t, json.Unmarshal(jsonBytes, got))
	require.True(t, expected.Equals(got))
}

func TestEthSECP256K1PublicKeyUnmarshalJSONErrors(t *testing.T) {
	got := new(ETHSECP256K1PublicKey)
	// not a json string
	require.Error(t, json.Unmarshal([]byte(`123`), got))
	// not a hex string
	require.Error(t, json.Unmarshal([]byte(`"not-hex"`), got))
	// valid hex but not a valid public key
	require.Error(t, json.Unmarshal([]byte(fmt.Sprintf("%q", hex.EncodeToString(make([]byte, ETHSECP256K1PubKeySize)))), got))
}

// newTestEthTransaction() returns a signed ethereum transaction, its signer and its unsigned template
func newTestEthTransaction(t *testing.T, privateKey PrivateKeyI) (types.Signer, *types.Transaction, *types.LegacyTx) {
	t.Helper()
	ecdsaKey, err := ethCrypto.ToECDSA(privateKey.Bytes())
	require.NoError(t, err)
	to := common.BytesToAddress(privateKey.PublicKey().Address().Bytes())
	signer := types.NewEIP155Signer(big.NewInt(1))
	template := &types.LegacyTx{
		Nonce:    1,
		GasPrice: big.NewInt(1),
		Gas:      21000,
		To:       &to,
		Value:    big.NewInt(100),
	}
	tx, err := types.SignTx(types.NewTx(template), signer, ecdsaKey)
	require.NoError(t, err)
	return signer, tx, template
}

func TestRecoverPublicKey(t *testing.T) {
	privateKey, err := NewETHSECP256K1PrivateKey()
	require.NoError(t, err)
	signer, tx, _ := newTestEthTransaction(t, privateKey)
	// recover the public key from the signed transaction
	got, err := RecoverPublicKey(signer, *tx)
	require.NoError(t, err)
	require.True(t, privateKey.PublicKey().Equals(got))
}

func TestRecoverPublicKeyInvalidSignature(t *testing.T) {
	privateKey, err := NewETHSECP256K1PrivateKey()
	require.NoError(t, err)
	signer, tx, template := newTestEthTransaction(t, privateKey)
	v, r, s := tx.RawSignatureValues()
	// an unsigned transaction has no signature values to recover from
	_, err = RecoverPublicKey(signer, *types.NewTx(&types.LegacyTx{Nonce: 1, GasPrice: big.NewInt(1), Gas: 21000}))
	require.ErrorIs(t, err, types.ErrInvalidSig)
	// an unrecognized 'v' value is rejected
	badV := *template
	badV.V, badV.R, badV.S = big.NewInt(5), r, s
	_, err = RecoverPublicKey(signer, *types.NewTx(&badV))
	require.ErrorIs(t, err, types.ErrInvalidSig)
	// a zeroed 's' value is not a valid signature value
	badS := *template
	badS.V, badS.R, badS.S = v, r, big.NewInt(0)
	_, err = RecoverPublicKey(signer, *types.NewTx(&badS))
	require.ErrorIs(t, err, types.ErrInvalidSig)
	// a signature that belongs to a different sighash doesn't recover this public key
	other, err := NewETHSECP256K1PrivateKey()
	require.NoError(t, err)
	_, otherTx, _ := newTestEthTransaction(t, other)
	otherV, otherR, otherS := otherTx.RawSignatureValues()
	tampered := *template
	tampered.V, tampered.R, tampered.S = otherV, otherR, otherS
	got, err := RecoverPublicKey(signer, *types.NewTx(&tampered))
	if err == nil {
		require.False(t, privateKey.PublicKey().Equals(got))
	}
}
