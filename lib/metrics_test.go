package lib

import (
	"testing"
	"time"

	"github.com/canopy-network/canopy/lib/crypto"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/require"
)

// metricValue() reads the current value of a gauge or counter metric
func metricValue(t *testing.T, metric prometheus.Metric) float64 {
	t.Helper()
	value := new(dto.Metric)
	require.NoError(t, metric.Write(value))
	if gauge := value.GetGauge(); gauge != nil {
		return gauge.GetValue()
	}
	return value.GetCounter().GetValue()
}

// NOTE: the metrics use the default prometheus registerer, so only a single Metrics
// object may be created for the entire test binary
var testMetrics *Metrics

// newTestMetrics() lazily creates the single metrics server used by the tests in this file
func newTestMetrics(t *testing.T) *Metrics {
	t.Helper()
	if testMetrics == nil {
		testMetrics = NewMetricsServer(newTestAddress(t), 1, "v1.0.0", MetricsConfig{
			MetricsEnabled:    true,
			PrometheusAddress: "127.0.0.1:0",
		}, NewNullLogger())
	}
	return testMetrics
}

func TestMetricsStartAndStop(t *testing.T) {
	metrics := newTestMetrics(t)
	// start sets the one-time chain id and software version metrics
	metrics.Start()
	require.Equal(t, float64(1), metricValue(t, metrics.ChainId))
	require.Equal(t, float64(1), metricValue(t, metrics.SoftwareVersion.WithLabelValues("v1.0.0")))
	// stop shuts the server down
	metrics.Stop()
}

func TestUpdateNodeMetrics(t *testing.T) {
	metrics := newTestMetrics(t)
	// a syncing node is 'alive' but not synced
	metrics.UpdateNodeMetrics(true)
	require.Equal(t, float64(1), metricValue(t, metrics.NodeStatus))
	require.Equal(t, float64(0), metricValue(t, metrics.SyncingStatus))
	// a synced node
	metrics.UpdateNodeMetrics(false)
	require.Equal(t, float64(1), metricValue(t, metrics.SyncingStatus))
}

func TestUpdatePeerMetrics(t *testing.T) {
	metrics := newTestMetrics(t)
	metrics.UpdatePeerMetrics(3, 1, 2)
	require.Equal(t, float64(3), metricValue(t, metrics.TotalPeers))
	require.Equal(t, float64(1), metricValue(t, metrics.InboundPeers))
	require.Equal(t, float64(2), metricValue(t, metrics.OutboundPeers))
}

func TestUpdateBFTMetrics(t *testing.T) {
	metrics := newTestMetrics(t)
	// each phase observes its own duration histogram
	for _, phase := range []Phase{
		Phase_ELECTION,
		Phase_ELECTION_VOTE,
		Phase_PROPOSE,
		Phase_PROPOSE_VOTE,
		Phase_PRECOMMIT,
		Phase_PRECOMMIT_VOTE,
		Phase_COMMIT,
		Phase_COMMIT_PROCESS,
	} {
		metrics.UpdateBFTMetrics(1, 2, 3, 4, phase, time.Now())
		require.Equal(t, float64(phase), metricValue(t, metrics.Phase))
	}
	require.Equal(t, float64(1), metricValue(t, metrics.Height))
	require.Equal(t, float64(2), metricValue(t, metrics.RootHeight))
	require.Equal(t, float64(3), metricValue(t, metrics.RootChainId))
	require.Equal(t, float64(4), metricValue(t, metrics.Round))
}

func TestUpdateValidator(t *testing.T) {
	metrics := newTestMetrics(t)
	address, nonSigner := newTestAddress(t).String(), newTestAddress(t, 1)
	tests := []struct {
		name           string
		detail         string
		stakeAmount    uint64
		unstaking      bool
		paused         bool
		delegate       bool
		compounding    bool
		isProducer     bool
		nonSigners     map[string]uint64
		doubleSigners  []crypto.AddressI
		expectedStatus float64
	}{
		{
			name:           "active compounding producer",
			detail:         "a staked validator that isn't paused nor unstaking is active",
			stakeAmount:    100,
			compounding:    true,
			isProducer:     true,
			expectedStatus: 1,
		},
		{
			name:           "unstaking",
			detail:         "an unstaking validator reports status 2",
			stakeAmount:    100,
			unstaking:      true,
			expectedStatus: 2,
		},
		{
			name:           "paused",
			detail:         "a paused validator reports status 3",
			stakeAmount:    100,
			paused:         true,
			expectedStatus: 3,
		},
		{
			name:           "unstaked delegate",
			detail:         "a validator without stake reports status 0",
			delegate:       true,
			expectedStatus: 0,
		},
		{
			name:           "non signer and double signer",
			detail:         "the validator is counted among the non signers and the double signers",
			stakeAmount:    100,
			nonSigners:     map[string]uint64{address: 1},
			doubleSigners:  []crypto.AddressI{nonSigner},
			expectedStatus: 1,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			metrics.UpdateValidator(address, test.stakeAmount, test.unstaking, test.paused, test.delegate,
				test.compounding, test.isProducer, test.nonSigners, test.doubleSigners)
			require.Equal(t, test.expectedStatus, metricValue(t, metrics.ValidatorStatus.WithLabelValues(address)))
			require.Equal(t, float64(test.stakeAmount), metricValue(t, metrics.ValidatorStakeAmount.WithLabelValues(address)))
			require.Equal(t, boolToFloat(test.compounding), metricValue(t, metrics.ValidatorCompounding.WithLabelValues(address)))
			require.Equal(t, boolToFloat(!test.delegate), metricValue(t, metrics.ValidatorType.WithLabelValues(address)))
			require.Equal(t, boolToFloat(test.isProducer), metricValue(t, metrics.ValidatorBlockProducer.WithLabelValues(address)))
			// the validator is a non signer only if it's in the non signers map
			require.Equal(t, boolToFloat(len(test.nonSigners) != 0), metricValue(t, metrics.ValidatorNonSigner.WithLabelValues(address)))
			require.Equal(t, float64(len(test.nonSigners)), metricValue(t, metrics.ValidatorNonSignerCount.WithLabelValues("any")))
			// the double signers in this test are other validators
			require.Equal(t, float64(0), metricValue(t, metrics.ValidatorDoubleSigner.WithLabelValues(address)))
			require.Equal(t, float64(len(test.doubleSigners)), metricValue(t, metrics.ValidatorDoubleSignerCount.WithLabelValues("any")))
		})
	}
	// a double signing validator is flagged
	metrics.UpdateValidator(address, 100, false, false, false, false, false, nil, []crypto.AddressI{newTestAddress(t)})
	require.Equal(t, float64(1), metricValue(t, metrics.ValidatorDoubleSigner.WithLabelValues(address)))
}

// boolToFloat() converts a boolean into the gauge value used by the validator metrics
func boolToFloat(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func TestUpdateValidatorCountAndAccount(t *testing.T) {
	metrics := newTestMetrics(t)
	address := newTestAddress(t).String()
	metrics.UpdateValidatorCount(7)
	require.Equal(t, float64(7), metricValue(t, metrics.ValidatorCount.WithLabelValues("total")))
	metrics.UpdateAccount(address, 1000)
	require.Equal(t, float64(1000), metricValue(t, metrics.AccountBalance.WithLabelValues(address)))
}

func TestUpdateStoreMetrics(t *testing.T) {
	metrics := newTestMetrics(t)
	// a non-zero start time updates the partition metrics
	metrics.UpdateStoreMetrics(100, 5, time.Now(), time.Now())
	require.Equal(t, float64(100), metricValue(t, metrics.DBPartitionSize))
	require.Equal(t, float64(5), metricValue(t, metrics.DBPartitionEntries))
	// a zero start time updates the commit metrics
	metrics.UpdateStoreMetrics(200, 10, time.Time{}, time.Now())
	require.Equal(t, float64(200), metricValue(t, metrics.DBCommitSize))
	require.Equal(t, float64(10), metricValue(t, metrics.DBCommitEntries))
}

func TestUpdateStoreJobMetrics(t *testing.T) {
	metrics := newTestMetrics(t)
	// zero durations aren't observed
	metrics.UpdateStoreJobMetrics(0, 0, 0)
	// positive durations are observed
	metrics.UpdateStoreJobMetrics(time.Second, time.Second, time.Second)
}

func TestUpdateBlockMetrics(t *testing.T) {
	metrics := newTestMetrics(t)
	// a block proposed by another node doesn't increment the proposer count
	before := metricValue(t, metrics.ProposerCount)
	metrics.UpdateBlockMetrics(newTestAddressBytes(t, 1), 100, 2, 3, time.Second)
	require.Equal(t, before, metricValue(t, metrics.ProposerCount))
	require.Equal(t, float64(100), metricValue(t, metrics.BlockSize))
	require.Equal(t, float64(2), metricValue(t, metrics.BlockNumTxs))
	require.Equal(t, float64(3), metricValue(t, metrics.BlockVDFIterations))
	// a block proposed by this node does
	metrics.UpdateBlockMetrics(newTestAddressBytes(t), 100, 2, 3, time.Second)
	require.Equal(t, before+1, metricValue(t, metrics.ProposerCount))
}

func TestUpdateMempoolAndTxMetrics(t *testing.T) {
	metrics := newTestMetrics(t)
	metrics.UpdateMempoolMetrics(3, 1000)
	require.Equal(t, float64(3), metricValue(t, metrics.MempoolTxCount))
	require.Equal(t, float64(1000), metricValue(t, metrics.MempoolSize))
	metrics.UpdateLargestTxSize(500)
	require.Equal(t, float64(500), metricValue(t, metrics.LargestTxSize))
	metrics.UpdateGetRootChainInfo(time.Now())
}

func TestSetStartupBlock(t *testing.T) {
	metrics := newTestMetrics(t)
	metrics.SetStartupBlock(10)
	require.Equal(t, float64(10), metricValue(t, metrics.StartupBlock))
	// the startup block is only set once per run
	metrics.SetStartupBlock(20)
	require.Equal(t, float64(10), metricValue(t, metrics.StartupBlock))
}

func TestUpdateNonSignerPercent(t *testing.T) {
	metrics := newTestMetrics(t)
	// create a validator set where 1 of 2 validators signed
	validatorSet, err := NewValidatorSet(&ConsensusValidators{ValidatorSet: []*ConsensusValidator{
		{PublicKey: newTestPublicKeyBytes(t), VotingPower: 1},
		{PublicKey: newTestPublicKeyBytes(t, 1), VotingPower: 1},
	}})
	require.NoError(t, err)
	multiKey := validatorSet.MultiKey.Copy()
	require.NoError(t, multiKey.AddSigner(newTestKeyGroup(t).PrivateKey.Sign([]byte("message")), 0))
	signature, e := multiKey.AggregateSignatures()
	require.NoError(t, e)
	metrics.UpdateNonSignerPercent(&AggregateSignature{Signature: signature, Bitmap: multiKey.Bitmap()}, validatorSet)
	require.Equal(t, float64(50), metricValue(t, metrics.NonSignerPercent))
	// an invalid bitmap logs the error and leaves the metric untouched
	metrics.UpdateNonSignerPercent(&AggregateSignature{Signature: signature, Bitmap: []byte("invalid-bitmap")}, validatorSet)
	require.Equal(t, float64(50), metricValue(t, metrics.NonSignerPercent))
}

func TestNilMetricsAreNoOps(t *testing.T) {
	// every update is a no-op on a nil metrics object
	var metrics *Metrics
	require.NotPanics(t, func() {
		metrics.Start()
		metrics.Stop()
		metrics.UpdateNodeMetrics(true)
		metrics.UpdatePeerMetrics(1, 1, 1)
		metrics.UpdateBFTMetrics(1, 1, 1, 1, Phase_ELECTION, time.Now())
		metrics.UpdateValidator("address", 1, false, false, false, false, false, nil, nil)
		metrics.UpdateValidatorCount(1)
		metrics.UpdateAccount("address", 1)
		metrics.UpdateStoreMetrics(1, 1, time.Now(), time.Now())
		metrics.UpdateStoreJobMetrics(time.Second, time.Second, time.Second)
		metrics.UpdateBlockMetrics(nil, 1, 1, 1, time.Second)
		metrics.UpdateMempoolMetrics(1, 1)
		metrics.UpdateNonSignerPercent(nil, ValidatorSet{})
		metrics.UpdateLargestTxSize(1)
		metrics.UpdateGetRootChainInfo(time.Now())
		metrics.SetStartupBlock(1)
	})
}
