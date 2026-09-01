{
  description = "Reproducible AdalQarau development environment";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { nixpkgs, ... }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
      ];
      forAllSystems = nixpkgs.lib.genAttrs systems;
    in
    {
      formatter = forAllSystems (system: nixpkgs.legacyPackages.${system}.nixfmt);

      devShells = forAllSystems (
        system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
        in
        {
          default = pkgs.mkShell {
            packages = with pkgs; [
              nodejs_26
              (pnpm_11.override { nodejs-slim = nodejs-slim_26; })
              go_1_26
              just
              git
              direnv
              buf
              golangci-lint
              govulncheck
              gitleaks
              sqlc
              protolint
              squawk
              protobuf
              gotools
              go-minimock
              grpc-gateway
              protoc-gen-go
              protoc-gen-validate
              protoc-gen-go-vtproto
              protoc-gen-connect-go
              curl
              openssh
            ];

            shellHook = ''
              export PATH="$PWD/src/backend/bin:$PATH"
            '';
          };
        }
      );
    };
}
