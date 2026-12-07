{
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs =
    { self, nixpkgs }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
      ];

      forAllSystems = nixpkgs.lib.genAttrs systems;
    in
    {
      packages = forAllSystems (
        system:
        let
          pkgs = import nixpkgs { inherit system; };
        in
        {
          default = pkgs.buildGo127Module {
            pname = "yasp";
            version = "0.1.1";

            src = self;

            subPackages = [ "cmd/yasp" ];

            vendorHash = "sha256-YyJ+UztlRR0LuKIudt97ne5/LHTexDxxdPT6YU70bOE=";

            env.CGO_ENABLED = 0;

            postInstall = ''
              install -Dm644 ${self}/assets/icon-256.png \
                $out/share/icons/hicolor/256x256/apps/yasp.png

              install -Dm644 /dev/stdin \
                $out/share/applications/yasp.desktop <<EOF
              [Desktop Entry]
              Version=1.0
              Type=Application
              Name=YASP
              GenericName=TUI server picker for CS2
              Comment=TUI server picker for CS2
              Exec=$out/bin/yasp
              Icon=yasp
              Terminal=true
              Categories=Utility;
              EOF
            '';
          };

          meta = {
            description = "TUI server picker for CS2";
            homepage = "https://github.com/dom1torii/yet-another-server-picker";
            license = pkgs.lib.licenses.mit;
            mainProgram = "yasp";
            platforms = pkgs.lib.platforms.linux;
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
              go_1_27
              go-task
              gopls
              gotools
              git
              nixfmt
              goreleaser
            ];

            shellHook = ''
              export CGO_ENABLED=0
              export PATH="$PATH:$(go env GOPATH)/bin"

              go install github.com/akavel/rsrc@latest
            '';
          };
        }
      );
    };
}
