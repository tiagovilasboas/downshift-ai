// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"strings"
	"testing"
)

// The families wired to a compressor accept the read, build and test forms and
// refuse every form that writes, publishes, watches or opens a server.
func TestFamilyOf_WiredFamiliesAcceptAndRefuse(t *testing.T) {
	cases := []struct {
		command string
		want    Family
	}{
		{"rspec", FamilyRspec},
		{"rspec spec/models/invoice_spec.rb", FamilyRspec},
		{"rspec --init", FamilyNone},
		{"rspec -o report.txt", FamilyNone},
		{"rspec --out=report.txt", FamilyNone},

		{"ng test --watch=false", FamilyNgTest},
		{"npx ng test --no-watch --browsers=ChromeHeadless", FamilyNgTest},
		{"ng test", FamilyNone},
		{"ng test --watch=false --watch", FamilyNone},
		{"ng build", FamilyNgBuild},
		{"npx ng build --configuration production", FamilyNgBuild},
		{"ng build --watch", FamilyNone},
		{"ng serve", FamilyNone},
		{"ng generate component foo", FamilyNone},
		{"pnpm exec ng build", FamilyNgBuild},
		{"bunx ng test --watch=false", FamilyNgTest},

		{"mvn -B test", FamilyMaven},
		{"mvn -q -o clean test", FamilyMaven},
		{"mvn compile", FamilyMaven},
		{"mvn test-compile", FamilyMaven},
		{"mvnd test", FamilyMaven},
		{"mvnd -B clean package -DskipTests", FamilyMaven},
		{"mvnd compile", FamilyMaven},
		{"mvn -B", FamilyNone},
		{"mvnd", FamilyNone},
		{"mvnd deploy", FamilyNone},
		{"mvnd clean deploy", FamilyNone},
		{"mvnd --stop", FamilyNone},
		{"mvnd test -Pci", FamilyNone},
		{"mvnd test -T 4", FamilyNone},
		{"mvn -s settings.xml test", FamilyNone},
		{"mvnd spring-boot:run", FamilyNone},
		{"mvnd release:prepare", FamilyNone},

		{"rake test", FamilyRakeTest},
		{"bundle exec rake test", FamilyRakeTest},
		{"bundle exec rake db:migrate", FamilyNone},
		{"rake", FamilyNone},
		{"rake db:migrate", FamilyNone},
		{"rake test TEST=test/foo_test.rb", FamilyNone},
		{"bin/rake test", FamilyRakeTest},
		{"rails test", FamilyRakeTest},
		{"bin/rails test", FamilyRakeTest},
		{"bundle exec rails test", FamilyRakeTest},
		{"bin/rails test test/models/user_test.rb:12", FamilyRakeTest},
		{"bin/rails test -n test_login", FamilyNone},
		{"rails test --fail-fast", FamilyNone},
		{"rails server", FamilyNone},
		{"bin/rails db:migrate", FamilyNone},

		{"rubocop", FamilyRubocop},
		{"rubocop app/ --format clang", FamilyRubocop},
		{"rubocop -a", FamilyNone},
		{"rubocop -A app/", FamilyNone},
		{"rubocop -aF", FamilyNone},
		{"rubocop --auto-correct", FamilyNone},
		{"rubocop --autocorrect-all", FamilyNone},
		{"rubocop -o out.txt", FamilyNone},
		{"rubocop --out=out.txt", FamilyNone},
		{"rubocop --auto-gen-config", FamilyNone},
		{"rubocop --format json", FamilyNone},
		{"rubocop -f json", FamilyNone},
		{"rubocop --format=simple", FamilyNone},

		{"dotnet test", FamilyDotnetTest},
		{"dotnet test --no-build -c Release", FamilyDotnetTest},
		{"dotnet test --diag log.txt", FamilyNone},
		{"dotnet test -d log.txt", FamilyNone},
		{"dotnet test --results-directory out", FamilyNone},

		{"ctest", FamilyCTest},
		{"ctest --output-on-failure --test-dir build -j4", FamilyCTest},
		{"ctest -S build.cmake", FamilyNone},
		{"ctest --script=build.cmake", FamilyNone},
		{"ctest --build-and-test . build", FamilyNone},
		{"ctest --output-log test.log", FamilyNone},
		{"ctest --output-junit out.xml", FamilyNone},
		{"ctest -D Experimental", FamilyNone},

		{"swift test", FamilySwiftTest},
		{"swift test --filter MathTests", FamilySwiftTest},
		{"swift build", FamilySwift},

		{"mix test", FamilyMixTest},
		{"mix test test/ledger/invoice_test.exs", FamilyMixTest},
		{"mix test --listen-on-stdin", FamilyNone},
		{"mix compile", FamilyMix},

		{"phpstan", FamilyPHPStan},
		{"phpstan analyse src --level=8", FamilyPHPStan},
		{"vendor/bin/phpstan analyze", FamilyPHPStan},
		{"vendor/bin/ecs check", FamilyECS},
		{"php vendor/bin/ecs check src", FamilyECS},
		{"ecs check --clear-cache", FamilyECS},
		{"vendor/bin/ecs check --fix", FamilyNone},
		{"vendor/bin/ecs", FamilyNone},
		{"vendor/bin/ecs list", FamilyNone},
		{"vendor/bin/paratest", FamilyPHPUnit},
		{"gt log", FamilyGtLog},
		{"gt log --stack", FamilyGtLog},
		{"gt log short", FamilyNone},
		{"gt log --steps 2", FamilyNone},
		{"gt status", FamilyGitStatus},
		{"gt diff", FamilyGitDiff},
		{"gt submit", FamilyNone},
		{"gt sync", FamilyNone},
		{"gt create x -m y", FamilyNone},
		{"gt", FamilyNone},
		{"diff -u a.txt b.txt", FamilyDiff},
		{"diff -ru old new", FamilyDiff},
		{"diff -r -u -N old new", FamilyDiff},
		{"diff --unified --recursive old new", FamilyDiff},
		{"diff a.txt b.txt", FamilyDiff},
		{"diff -r a b", FamilyDiff},
		{"diff a.txt", FamilyNone},
		{"diff a.txt b.txt c.txt", FamilyNone},
		{"diff -q a.txt b.txt", FamilyNone},
		{"diff - b.txt", FamilyNone},
		{"diff -c a.txt b.txt", FamilyNone},
		{"diff -y a.txt b.txt", FamilyNone},
		{"diff -U 5 a.txt b.txt", FamilyNone},
		{"diff -u - b.txt", FamilyNone},
		{"diff -u a.txt", FamilyNone},
		{"diff -u a b c", FamilyNone},
		{"diff -u --from-file=a b", FamilyNone},
		{"poetry run pytest", FamilyPytest},
		{"poetry run pytest -q tests/", FamilyPytest},
		{"uv run pytest", FamilyPytest},
		{"pdm run mypy src", FamilyMypy},
		{"uv run ruff check .", FamilyRuff},
		{"poetry run black --check .", FamilyBlack},
		{"uv run --with x pytest", FamilyUvRun},
		{"poetry run bash -c pytest", FamilyPoetry},
		{"poetry run python script.py", FamilyPoetry},
		{"poetry show", FamilyPoetry},
		{"pnpm list", FamilyPnpmList},
		{"pnpm ls --depth 1", FamilyPnpmList},
		{"pnpm list --depth=2 --prod react", FamilyPnpmList},
		{"pnpm list -r", FamilyPnpmList},
		{"pnpm list --json", FamilyNone},
		{"pnpm list --parseable", FamilyNone},
		{"pnpm list --long", FamilyNone},
		{"pnpm ll", FamilyNone},
		{"php vendor/bin/paratest --processes=4", FamilyPHPUnit},
		{"phpstan analyse --generate-baseline", FamilyNone},
		{"phpstan analyse --watch", FamilyNone},
		{"phpstan clear-result-cache", FamilyNone},

		{"docker build -t api .", FamilyDockerBuild},
		{"docker build --no-cache -f Dockerfile.dev .", FamilyDockerBuild},
		{"docker build --push -t api .", FamilyNone},
		{"docker build -o out .", FamilyNone},
		{"docker build --output=type=local,dest=out .", FamilyNone},
		{"docker build --secret id=npm,src=.npmrc .", FamilyNone},
		{"docker build https://example.com/org/repo.tar.gz", FamilyNone},
		{"docker build github.com/user/repo", FamilyNone},
		{"docker build git@gitlab.com:x/y", FamilyNone},
		{"docker build -t api git@gitlab.com:x/y.git#main", FamilyNone},
		{"docker build ./repo.git", FamilyNone},
		{"docker build --iidfile id.txt .", FamilyNone},
		{"docker build --iidfile=id.txt .", FamilyNone},
		{"docker build --metadata-file meta.json .", FamilyNone},
		{"docker build --metadata-file=meta.json .", FamilyNone},
		{"docker rm api", FamilyNone},
		{"docker rmi api", FamilyNone},
		{"docker run api", FamilyNone},

		{"docker ps", FamilyDockerPS},
		{"docker ps -a", FamilyDockerPS},
		{"docker images", FamilyDockerImages},
		{"docker images -a", FamilyDockerImages},

		{"kubectl get pods", FamilyKubectlGet},
		{"kubectl get pods -n prod", FamilyKubectlGet},
		{"kubectl get pods -w", FamilyNone},
		{"kubectl get pods --watch", FamilyNone},
		{"kubectl get pods --watch-only", FamilyNone},
		{"kubectl delete pod api", FamilyNone},
		{"kubectl apply -f x.yaml", FamilyNone},
		// oc (OpenShift) prints kubectl's tables and keeps its refusals.
		{"oc get pods", FamilyKubectlGet},
		{"oc get pods -w", FamilyNone},
		{"oc describe pod api", FamilyKubectlDescribe},
		{"oc logs api", FamilyKubectlLogs},
		{"oc top pods", FamilyKubectlTop},
		{"oc delete pod api", FamilyNone},
		{"oc apply -f x.yaml", FamilyNone},

		// bunx and bundle exec run the same tool.
		{"bunx vitest run", FamilyVitest},
		{"bunx vitest watch", FamilyNone},
		{"bunx bun test", FamilyNone},
		{"bundle exec rspec", FamilyRspec},
		{"bundle exec rspec --init", FamilyNone},
		{"bundle exec rubocop", FamilyRubocop},
		{"bundle exec rubocop -a", FamilyNone},
		{"bundle exec rails server", FamilyNone},

		{"git stash list", FamilyGitStash},

		{"cargo clippy", FamilyCargoClippy},
		{"cargo clippy --all-targets -- -D warnings", FamilyCargoClippy},
		{"cargo clippy --fix", FamilyNone},
		{"cargo clippy --fix --allow-dirty", FamilyNone},
		{"terraform apply", FamilyNone},
	}
	for _, c := range cases {
		t.Run(c.command, func(t *testing.T) {
			if got := FamilyOf(strings.Fields(c.command)); got != c.want {
				t.Fatalf("FamilyOf(%q) = %q, want %q", c.command, got, c.want)
			}
		})
	}
}

// A container exec inherits the refusals of its inner command.
func TestFamilyOf_ContainerExecInheritsRefusals(t *testing.T) {
	if got := FamilyOf(strings.Fields("docker compose exec -T app rspec")); got != FamilyRspec {
		t.Fatalf("exec rspec = %q", got)
	}
	if got := FamilyOf(strings.Fields("docker compose exec -T app rspec --init")); got != FamilyNone {
		t.Fatalf("exec rspec --init = %q, want none", got)
	}
}

// Every wired family has a compressor format, so a refusal never hides a
// family that compacts.
func TestWiredFamiliesHaveFormats(t *testing.T) {
	for _, f := range []Family{FamilyRspec, FamilyRubocop, FamilyDotnetTest, FamilySwiftTest, FamilyMixTest, FamilyPHPStan, FamilyDockerBuild,
		FamilyDockerPS, FamilyDockerImages, FamilyKubectlGet, FamilyGitStash} {
		if !compactibleFamily(f) {
			t.Errorf("%q has no expectedFormats entry", f)
		}
	}
}
