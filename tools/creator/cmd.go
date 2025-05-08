package creator

import (
	"github.com/spf13/cobra"
)

var (
	Command = &cobra.Command{
		Use:   "create",
		Short: "creator",
		Long:  `creator`,
		Run: func(cmd *cobra.Command, args []string) {

		},
	}
)
