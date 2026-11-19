package htlcswitch

import (
	"testing"

	"github.com/lightningnetwork/lnd/lnwire"
	"github.com/stretchr/testify/require"
)

// TestExternalCloseHold checks commitment and add admission without starting
// a link or exchanging messages. Ordinary flushing is not a commitment hold.
func TestExternalCloseHold(t *testing.T) {
	t.Parallel()

	state, _, err := createTestChannel(
		t, alicePrivKey, bobPrivKey, 100000, 100000, 1000, 1000,
		lnwire.ShortChannelID{},
	)
	require.NoError(t, err)
	link := &channelLink{channel: state.channel}
	require.True(t, link.channel.IsChannelClean())
	link.DisableAdds(Incoming)
	link.DisableAdds(Outgoing)
	require.False(t, link.externalCloseFrozen())

	for range 2 {
		link.SetExternalCloseHold(true)
		link.EnableAdds(Incoming)
		link.EnableAdds(Outgoing)
		require.True(t, link.IsFlushing(Incoming))
		require.True(t, link.IsFlushing(Outgoing))
		require.True(t, link.externalCloseFrozen())
		require.NoError(t, link.handleUpdateFee(t.Context()))
		require.NoError(t, link.updateCommitTx(t.Context()))
	}

	link.DisableAdds(Incoming)
	link.SetExternalCloseHold(false)
	require.False(t, link.externalCloseFrozen())
	require.True(t, link.IsFlushing(Incoming))
	require.False(t, link.IsFlushing(Outgoing))
}
