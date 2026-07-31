{
  description = "AdalQarau development environment";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs = { nixpkgs, ... }:
    let
      systems = [ "x86_64-linux" "aarch64-linux" ];
      forAllSystems = nixpkgs.lib.genAttrs systems;
    in {
      devShells = forAllSystems (system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
          playwrightLibraries = with pkgs; [
            alsa-lib
            at-spi2-atk
            atk
            cairo
            cups
            dbus
            expat
            glib
            libdrm
            libgbm
            libxkbcommon
            nspr
            nss
            pango
            systemd
            libx11
            libxcomposite
            libxdamage
            libxext
            libxfixes
            libxrandr
            libxcb
          ];
        in {
          default = pkgs.mkShell {
            packages = with pkgs; [
              nodejs_26
              pnpm_11
              go_1_26
              just
              git
              direnv
              buf
              golangci-lint
              sqlc
              protolint
              squawk
              protobuf
              gotools
              curl
              openssh
            ];

            shellHook = ''
              export PATH="$PWD/src/backend/bin:$PATH"
              export LD_LIBRARY_PATH="${pkgs.lib.makeLibraryPath playwrightLibraries}''${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
            '';
          };
        });
    };
}
