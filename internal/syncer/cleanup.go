package syncer

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/nais/nais-github-teamsync/internal/naisapi"
)

// prune is called only after a successful full reconciliation. It considers only
// GitHub teams owned by the managed parent, never unrelated organization teams.
func (s *Syncer) prune(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	slugs, err := s.Reconciler.ManagedTeamSlugs(ctx)
	if err != nil {
		return fmt.Errorf("list managed GitHub teams for cleanup: %w", err)
	}
	// Re-read Nais after reconciliation so newly added teams are protected before
	// any orphan deletion starts. Nais and GitHub use the same team slug.
	teams, err := s.teams(ctx)
	if err != nil {
		return err
	}
	// A false entry is a filtered Nais team. A missing entry is an orphan.
	desired := make(map[string]bool, len(teams))
	for _, team := range teams {
		desired[strings.ToLower(team.Slug)] = s.TeamFilter.Includes(team.Slug)
	}
	for _, slug := range slugs {
		if err := ctx.Err(); err != nil {
			return err
		}
		included, exists := desired[strings.ToLower(slug)]
		if included {
			continue
		}
		reason := "orphan"
		if exists {
			reason = "team filter"
		}
		if err := s.deleteDuringCleanup(ctx, slug, s.Log.With("reason", reason)); err != nil {
			return fmt.Errorf("delete managed GitHub team %q during cleanup (%s): %w", slug, reason, err)
		}
	}
	return ctx.Err()
}

func (s *Syncer) deleteDuringCleanup(ctx context.Context, slug string, log *slog.Logger) error {
	ctx, cancel := context.WithTimeout(ctx, s.TeamTimeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return err
	}
	err := s.Reconciler.Delete(ctx, s.Client, &naisapi.Team{Slug: slug}, log)
	return errors.Join(err, ctx.Err())
}
