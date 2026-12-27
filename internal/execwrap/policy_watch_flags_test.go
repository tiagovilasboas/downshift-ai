// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"strings"
	"testing"
)

// The watch form of an allowlisted command never exits, so it is not wrapped;
// the closest form that does exit still is.
func TestFamilyOf_RefusesWatchForms(t *testing.T) {
	cases := []struct {
		refused, wrapped string
	}{
		{"npm test -- --watch", "npm test"},
		{"npm test -- --watchAll", "npm test -- --watchAll=false"},
		{"npm run build -- --watch", "npm run build -w pkg"}, // npm's -w is --workspace
		{"pnpm test --watch", "pnpm test"},
		{"pnpm run build --watch", "pnpm run build"},
		{"yarn test --watch", "yarn test"},
		{"yarn build --watch", "yarn build"},
		{"bun test --watch", "bun test"},
		{"bun test --hot", "bun test"},
		{"bun run build --watch", "bun run build"},
		{"npx vite build --watch", "npx vite build"},
		{"vite build -w", "vite build"},
		{"jest --watch-all", "jest"},
		{"tsc --noEmit --w", "tsc --noEmit"},
		{"kubectl get pods -Aw", "kubectl get pods -owide"},
		{"kubectl get pods -wA", "kubectl get pods -A"},
		{"nx run app:test --watch", "nx run app:test"},
		{"npx turbo run test -- --watch", "npx turbo run test"},
		{"lerna run test -- --watch", "lerna run test"},
		{"npx playwright test --ui", "npx playwright test"},
		{"playwright test --ui-port=0", "playwright test"},
		{"./gradlew build --continuous", "./gradlew build"},
		{"gradle -t build", "gradle -Dtest build"},
		{"pytest --looponfail", "pytest"},
		{"python -m pytest -f", "python -m pytest -rf"},
		{"pyright -w", "pyright"},
		{"pyright --watch", "pyright"},
		{"ruff check --watch", "ruff check"},
		{"uv run ruff check -w", "uv run ruff check"},
		{"uv run pytest --looponfail", "uv run pytest"},
		{"pest --watch", "pest"},
		{"task build --watch", "task build"},
		{"task -w build", "task build"},
		{"dart run build_runner watch", "dart run build_runner build"},
		{"dart run build_runner serve", "dart run build_runner build"},
		{"sbt ~test", "sbt test"},
	}
	for _, c := range cases {
		if f := FamilyOf(strings.Fields(c.refused)); f != FamilyNone {
			t.Errorf("%q wrapped as %q, want refused", c.refused, f)
		}
		if f := FamilyOf(strings.Fields(c.wrapped)); f == FamilyNone {
			t.Errorf("%q refused, want wrapped", c.wrapped)
		}
	}
}
