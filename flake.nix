{
  description = "AdalQarau local development shell";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { nixpkgs, ... }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
        "x86_64-darwin"
      ];

      forAllSystems = nixpkgs.lib.genAttrs systems;

      mkAqLocal =
        pkgs:
        pkgs.writeShellApplication {
          name = "aq-local";
          runtimeInputs = with pkgs; [
            git
            go_1_26
            lsof
            openssh
            pnpm
          ];
          text = ''
            set -euo pipefail

            root="$(git rev-parse --show-toplevel)"
            remote_env=""
            tunnel_pid=""
            backend_pid=""
            frontend_pid=""

            cleanup() {
              set +e
              if [[ -n "$frontend_pid" ]]; then kill "$frontend_pid" 2>/dev/null; fi
              if [[ -n "$backend_pid" ]]; then kill "$backend_pid" 2>/dev/null; fi
              if [[ -n "$tunnel_pid" ]]; then kill "$tunnel_pid" 2>/dev/null; fi
              if [[ -n "$remote_env" && -f "$remote_env" ]]; then rm -f "$remote_env"; fi
            }

            port_is_listening() {
              lsof -tiTCP:"$1" -sTCP:LISTEN >/dev/null 2>&1
            }

            require_free_port() {
              if port_is_listening "$1"; then
                echo "Port $1 is already in use. Stop the existing process first." >&2
                exit 1
              fi
            }

            trap cleanup EXIT INT TERM

            require_free_port 3000
            require_free_port 7000
            require_free_port 5432
            require_free_port 9000
            require_free_port 9001
            require_free_port 5000

            ssh -N \
              -L 5432:localhost:5432 \
              -L 9000:localhost:9000 \
              -L 9001:localhost:9001 \
              -L 5000:localhost:5000 \
              aq &
            tunnel_pid="$!"

            for _ in {1..30}; do
              if port_is_listening 5432 && port_is_listening 9000 && port_is_listening 9001 && port_is_listening 5000; then
                break
              fi
              sleep 0.2
            done

            if ! port_is_listening 5432 || ! port_is_listening 9000 || ! port_is_listening 9001 || ! port_is_listening 5000; then
              echo "SSH tunnel did not become ready." >&2
              exit 1
            fi

            remote_env="$(mktemp)"
            ssh aq 'cat /home/vm/adalqarau/.env' > "$remote_env"

            (
              set -a
              # shellcheck disable=SC1090
              . "$remote_env"
              set +a
              cd "$root/src/backend"
              export DB_HOST=127.0.0.1
              export DB_PORT=5432
              export MINIO_ENDPOINT=http://127.0.0.1:9000
              export AUTHULA_DATABASE_URL="postgres://$DB_USER:$DB_PASSWORD@127.0.0.1:5432/authula?sslmode=disable"
              export AUTHULA_BASE_URL=http://127.0.0.1:3000
              export FRONTEND_ORIGIN=http://127.0.0.1:3000
              export TELEGRAM_DISABLED=1
              export TELEGRAM_BOT_REQUIRED=false
              exec go run ./cmd/api
            ) &
            backend_pid="$!"

            (
              cd "$root/src/frontend"
              export VITE_API_BASE_URL=http://127.0.0.1:7000
              exec pnpm dev --host 127.0.0.1 --port 3000
            ) &
            frontend_pid="$!"

            echo "AdalQarau local dev is starting:"
            echo "  frontend: http://127.0.0.1:3000"
            echo "  backend:  http://127.0.0.1:7000"
            echo "Press Ctrl+C to stop frontend/backend and the tunnel started by this command."

            wait -n "$backend_pid" "$frontend_pid"
          '';
        };
    in
    {
      packages = forAllSystems (
        system:
        let
          pkgs = import nixpkgs { inherit system; };
        in
        {
          aq-local = mkAqLocal pkgs;
          default = mkAqLocal pkgs;
        }
      );

      apps = forAllSystems (
        system:
        let
          pkgs = import nixpkgs { inherit system; };
          aq-local = mkAqLocal pkgs;
        in
        {
          aq-local = {
            type = "app";
            program = "${aq-local}/bin/aq-local";
          };
          default = {
            type = "app";
            program = "${aq-local}/bin/aq-local";
          };
        }
      );

      devShells = forAllSystems (
        system:
        let
          pkgs = import nixpkgs { inherit system; };
        in
        {
          default = pkgs.mkShell {
            packages = with pkgs; [
              (mkAqLocal pkgs)
              bash
              buf
              direnv
              git
              go_1_26
              golangci-lint
              golines
              go-tools
              goose
              just
              lsof
              nodejs_26
              openssh
              pnpm
              postgresql
              protolint
              sqlc
              squawk
            ];

            env = {
              VITE_API_BASE_URL = "http://127.0.0.1:7000";
              E2E_LOCAL_BASE_URL = "http://127.0.0.1:3000";
              E2E_LOCAL_API_BASE_URL = "http://127.0.0.1:7000";
            };
          };
        }
      );
    };
}
