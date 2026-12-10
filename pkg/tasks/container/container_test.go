// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package container

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/awnumar/memguard"
	"github.com/stretchr/testify/require"
	"zntr.io/harp/v2/pkg/sdk/cmdutil"
	"zntr.io/harp/v2/pkg/sdk/value/identity"
	"zntr.io/harp/v2/pkg/sdk/value/mock"
)

const (
	peerKey       = "v1.sk.qKXPnUP6-2Bb_4nYnmxOXyCdN4IV3AR5HooB33N3g2E"
	bundleFixture = "../../../test/fixtures/bundles/complete.bundle"
	pskFixture    = "Kw6tb0QWUH3vueG5uCvS6lAnUa00a5-lsM2aqOZk3MFvoDTUUyhjIdb6ZAG7eQt3LJ1QnJQQAZBLVGXQkx33kg"
)

func TestIdentityTask_Run_Gaps(t *testing.T) {
	t.Run("nil output writer", func(t *testing.T) {
		tsk := &IdentityTask{
			Description: "desc",
			Transformer: identity.Transformer(),
			Version:     ModernIdentity,
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("invalid version", func(t *testing.T) {
		tsk := &IdentityTask{
			OutputWriter: cmdutil.DiscardWriter(),
			Description:  "desc",
			Transformer:  identity.Transformer(),
			Version:      IdentityVersion(99),
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("transformer error", func(t *testing.T) {
		tsk := &IdentityTask{
			OutputWriter: cmdutil.DiscardWriter(),
			Description:  "desc",
			Transformer:  mock.Transformer(errors.New("boom")),
			Version:      ModernIdentity,
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("writer error", func(t *testing.T) {
		tsk := &IdentityTask{
			OutputWriter: func(ctx context.Context) (io.Writer, error) {
				return nil, errors.New("boom")
			},
			Description: "desc",
			Transformer: identity.Transformer(),
			Version:     ModernIdentity,
		}
		require.Error(t, tsk.Run(context.Background()))
	})
}

func TestSealTask_Run_Gaps(t *testing.T) {
	t.Run("dckd target mandatory", func(t *testing.T) {
		tsk := &SealTask{
			ContainerReader:       cmdutil.FileReader(bundleFixture),
			SealedContainerWriter: cmdutil.DiscardWriter(),
			OutputWriter:          cmdutil.DiscardWriter(),
			PeerPublicKeys:        []string{peerKey},
			DCKDMasterKey:         "Zm9v",
			DCKDTarget:            "",
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("dckd master key undecodable", func(t *testing.T) {
		tsk := &SealTask{
			ContainerReader:       cmdutil.FileReader(bundleFixture),
			SealedContainerWriter: cmdutil.DiscardWriter(),
			OutputWriter:          cmdutil.DiscardWriter(),
			PeerPublicKeys:        []string{peerKey},
			DCKDMasterKey:         "not base64 !!",
			DCKDTarget:            "target",
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("seal version fallback", func(t *testing.T) {
		tsk := &SealTask{
			ContainerReader:       cmdutil.FileReader(bundleFixture),
			SealedContainerWriter: cmdutil.DiscardWriter(),
			OutputWriter:          cmdutil.DiscardWriter(),
			PeerPublicKeys:        []string{peerKey},
			SealVersion:           99,
		}
		require.NoError(t, tsk.Run(context.Background()))
	})
}

func TestUnsealTask_Run_Gaps(t *testing.T) {
	t.Run("pre-shared key undecodable", func(t *testing.T) {
		tsk := &UnsealTask{
			ContainerReader: cmdutil.FileReader("../../../test/fixtures/bundles/complete.v1.sealed"),
			ContainerKey:    memguard.NewBufferFromBytes([]byte("v1.ck.MiVGh4KOmdzZbej17BZGChkCPZ9uK9uBWdPNU0GlBNg")),
			PreSharedKey:    memguard.NewBufferFromBytes([]byte("not base64 !!")),
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("pre-shared key mismatch", func(t *testing.T) {
		// The pre-shared key block runs before unsealing; the wrong key then
		// makes the unseal itself fail.
		tsk := &UnsealTask{
			ContainerReader: cmdutil.FileReader("../../../test/fixtures/bundles/complete.v1.sealed"),
			ContainerKey:    memguard.NewBufferFromBytes([]byte("v1.ck.MiVGh4KOmdzZbej17BZGChkCPZ9uK9uBWdPNU0GlBNg")),
			PreSharedKey:    memguard.NewBufferFromBytes([]byte(pskFixture)),
		}
		require.Error(t, tsk.Run(context.Background()))
	})
}
