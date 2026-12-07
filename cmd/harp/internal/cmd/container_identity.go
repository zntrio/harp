// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package cmd

import (
	"github.com/spf13/cobra"
	"go.uber.org/zap"
	"zntr.io/harp/v2/build/fips"
	"zntr.io/harp/v2/pkg/sdk/cmdutil"
	"zntr.io/harp/v2/pkg/sdk/log"
	"zntr.io/harp/v2/pkg/sdk/value"
	"zntr.io/harp/v2/pkg/sdk/value/encryption"
	"zntr.io/harp/v2/pkg/sdk/value/encryption/jwe"
	"zntr.io/harp/v2/pkg/tasks/container"
	"zntr.io/harp/v2/pkg/vault"
)

// -----------------------------------------------------------------------------.
type containerIdentityParams struct {
	outputPath       string
	description      string
	key              string
	passPhrase       string
	vaultTransitPath string
	vaultTransitKey  string
	version          uint
}

var containerIdentityCmd = func() *cobra.Command {
	params := containerIdentityParams{}

	cmd := &cobra.Command{
		Use:     "identity",
		Aliases: []string{"id"},
		Short:   "Generate container identity",
		Run: func(cmd *cobra.Command, _ []string) {
			// Initialize logger and context
			ctx, cancel := cmdutil.Context(cmd.Context(), "harp-identity", conf.Debug.Enabled, conf.Instrumentation.Logs.Level)
			defer cancel()

			// Prepare value transformer
			var (
				transformer    value.Transformer
				errTransformer error
			)
			switch {
			case params.key != "":
				transformer, errTransformer = encryption.FromKey(params.key)
			case params.passPhrase != "":
				transformer, errTransformer = jwe.Transformer(jwe.PBES2_HS512_A256KW, params.passPhrase)
			case params.vaultTransitKey != "" && params.vaultTransitPath != "":
				transformer, errTransformer = vault.Transformer(params.vaultTransitPath, params.vaultTransitKey, vault.Chacha20Poly1305)
			default:
				log.For(ctx).Fatal("unable to initialize value transformer, key or vault-transit-path or passphrase must be provided")
				return
			}
			if errTransformer != nil {
				log.For(ctx).Fatal("unable to initialize value transformer", zap.Error(errTransformer))
				return
			}

			// Prepare task
			t := &container.IdentityTask{
				OutputWriter: cmdutil.FileWriter(params.outputPath),
				Description:  params.description,
				Transformer:  transformer,
				Version:      container.IdentityVersion(params.version + 1),
			}

			// Run the task
			if err := t.Run(ctx); err != nil {
				log.For(ctx).Fatal("unable to execute task", zap.Error(err))
			}
		},
	}

	// Select default identity version.
	identityVersion := uint(container.ModernIdentity)
	if fips.Enabled() {
		identityVersion = uint(container.NISTIdentity)
	}

	// Flags
	cmd.Flags().StringVar(&params.outputPath, "out", "", "Identity information output ('-' for stdout or filename)")
	cmd.Flags().StringVar(&params.key, "key", "", "Transformer key")
	cmd.Flags().StringVar(&params.passPhrase, "passphrase", "", "Identity private key passphrase")
	cmd.Flags().StringVar(&params.vaultTransitPath, "vault-transit-path", "transit", "Vault transit backend mount path")
	cmd.Flags().StringVar(&params.vaultTransitKey, "vault-transit-key", "", "Use Vault transit encryption to protect identity private key")
	cmd.Flags().StringVar(&params.description, "description", "", "Identity description")
	log.CheckErr("unable to mark 'description' flag as required.", cmd.MarkFlagRequired("description"))
	cmd.Flags().UintVar(&params.version, "version", identityVersion-1, "Select identity version (0:legacy, 1:modern, 2:nist, 3:pqc)")
	return cmd
}
