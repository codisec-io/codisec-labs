package cmd

import (
	"context"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/codisec-io/codisec-labs/cli/internal/catalog"
)

// completeLab completa o primeiro argumento com os ids do catálogo.
func completeLab(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cat, err := catalog.NewClient().FetchCatalog(ctx)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	var ids []string
	for _, l := range cat.Labs {
		if strings.HasPrefix(l.ID, toComplete) {
			ids = append(ids, l.ID+"\t"+l.Title)
		}
	}
	return ids, cobra.ShellCompDirectiveNoFileComp
}

// completeLabAndTask completa o lab e, no segundo argumento, os ids dos
// passos desse lab.
func completeLabAndTask(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	switch len(args) {
	case 0:
		return completeLab(cmd, args, toComplete)
	case 1:
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		lab, err := catalog.NewClient().FetchLab(ctx, args[0])
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		var ids []string
		for _, t := range lab.Tasks {
			if strings.HasPrefix(t.ID, toComplete) {
				ids = append(ids, t.ID+"\t"+t.Title)
			}
		}
		return ids, cobra.ShellCompDirectiveNoFileComp
	}
	return nil, cobra.ShellCompDirectiveNoFileComp
}
