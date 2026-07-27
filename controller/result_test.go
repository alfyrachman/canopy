package controller

import (
	"testing"

	"github.com/canopy-network/canopy/lib"
	"github.com/stretchr/testify/require"
)

const testChainId, testRootChainId = uint64(2), uint64(1)

// newTestController() returns a controller with only the fields required by the certificate result logic
func newTestController(t *testing.T) *Controller {
	t.Helper()
	config := lib.DefaultConfig()
	config.ChainId = testChainId
	return &Controller{Config: config, log: lib.NewNullLogger()}
}

// newTestCertificateResult() returns an empty certificate result
func newTestCertificateResult() *lib.CertificateResult {
	return &lib.CertificateResult{
		RewardRecipients: &lib.RewardRecipients{},
		SlashRecipients:  new(lib.SlashRecipients),
	}
}

func TestAddPaymentPercent(t *testing.T) {
	controller, address := newTestController(t), []byte("winner")
	// an own root chain only pays out on the root chain id
	results := newTestCertificateResult()
	controller.AddPaymentPercent(&lib.LotteryWinner{Winner: address, Cut: 10}, results, true, testRootChainId)
	require.Len(t, results.RewardRecipients.PaymentPercents, 1)
	require.Equal(t, testRootChainId, results.RewardRecipients.PaymentPercents[0].ChainId)
	// a nested chain pays out on both the root chain id and the nested chain id
	results = newTestCertificateResult()
	controller.AddPaymentPercent(&lib.LotteryWinner{Winner: address, Cut: 10}, results, false, testRootChainId)
	require.Len(t, results.RewardRecipients.PaymentPercents, 2)
	require.Equal(t, testRootChainId, results.RewardRecipients.PaymentPercents[0].ChainId)
	require.Equal(t, testChainId, results.RewardRecipients.PaymentPercents[1].ChainId)
	// a repeat winner accumulates their percent instead of being added twice
	controller.AddPaymentPercent(&lib.LotteryWinner{Winner: address, Cut: 5}, results, false, testRootChainId)
	require.Len(t, results.RewardRecipients.PaymentPercents, 2)
	require.Equal(t, uint64(15), results.RewardRecipients.PaymentPercents[0].Percent)
	require.Equal(t, uint64(15), results.RewardRecipients.PaymentPercents[1].Percent)
	// a 0% cut isn't added
	controller.AddPaymentPercent(&lib.LotteryWinner{Winner: []byte("other"), Cut: 0}, results, false, testRootChainId)
	require.Len(t, results.RewardRecipients.PaymentPercents, 2)
}

func TestAddRewardRecipient(t *testing.T) {
	controller := newTestController(t)
	tests := []struct {
		name                    string
		detail                  string
		toAdd                   *lib.LotteryWinner
		expectedProposerCut     uint64
		expectedPaymentPercents int
	}{
		{
			name:                    "nil recipient",
			detail:                  "a nil recipient doesn't affect the proposer's cut",
			toAdd:                   nil,
			expectedProposerCut:     100,
			expectedPaymentPercents: 0,
		},
		{
			name:                    "empty recipient",
			detail:                  "a recipient without an address doesn't affect the proposer's cut",
			toAdd:                   &lib.LotteryWinner{Cut: 10},
			expectedProposerCut:     100,
			expectedPaymentPercents: 0,
		},
		{
			name:                    "cut exceeds the proposer's cut",
			detail:                  "the recipient is skipped to prevent an underflow of the proposer's cut",
			toAdd:                   &lib.LotteryWinner{Winner: []byte("winner"), Cut: 101},
			expectedProposerCut:     100,
			expectedPaymentPercents: 0,
		},
		{
			name:                    "valid recipient",
			detail:                  "the recipient's cut is subtracted from the proposer's cut",
			toAdd:                   &lib.LotteryWinner{Winner: []byte("winner"), Cut: 10},
			expectedProposerCut:     90,
			expectedPaymentPercents: 1,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			results := newTestCertificateResult()
			proposer := &lib.LotteryWinner{Winner: []byte("proposer"), Cut: 100}
			controller.AddRewardRecipient(proposer, test.toAdd, results, true, testRootChainId)
			require.Equal(t, test.expectedProposerCut, proposer.Cut)
			require.Len(t, results.RewardRecipients.PaymentPercents, test.expectedPaymentPercents)
		})
	}
}

func TestCalculateCheckpoint(t *testing.T) {
	controller, hash := newTestController(t), []byte("block-hash")
	// a height that isn't a multiple of the checkpoint frequency doesn't set a checkpoint
	results := newTestCertificateResult()
	controller.CalculateCheckpoint(&lib.BlockResult{
		BlockHeader: &lib.BlockHeader{Height: CheckpointFrequency + 1, Hash: hash},
	}, results)
	require.Nil(t, results.Checkpoint)
	// a height at the checkpoint frequency sets the checkpoint
	controller.CalculateCheckpoint(&lib.BlockResult{
		BlockHeader: &lib.BlockHeader{Height: CheckpointFrequency, Hash: hash},
	}, results)
	require.NotNil(t, results.Checkpoint)
	require.Equal(t, uint64(CheckpointFrequency), results.Checkpoint.Height)
	require.Equal(t, hash, results.Checkpoint.BlockHash)
}
