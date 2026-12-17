{
  description = "Spese — read-only mobile dashboard for Firefly III";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let pkgs = nixpkgs.legacyPackages.${system};
      in {
        packages.default = pkgs.buildGoModule {
          pname = "spese";
          version = "0.3.0";
          src = ./.;
          # make nix-build assembles the source with the private module.
          vendorHash = null;
          subPackages = [ "cmd/spese" ];
          ldflags = [ "-s" "-w" ];
          meta.mainProgram = "spese";
        };

        packages.docker = pkgs.dockerTools.buildLayeredImage {
          name = "spese";
          tag = "latest";
          contents = [ self.packages.${system}.default pkgs.cacert ];
          config = {
            Cmd = [ "/bin/spese" ];
            User = "65532:65532";
          };
        };

        devShells.default = pkgs.mkShell {
          packages = with pkgs; [ go_1_25 nodejs_24 gopls golangci-lint ];
          GOPRIVATE = "github.com/prodzombie/shored";
        };
      }
    ) // {
      nixosModules.default = { config, lib, ... }:
        let cfg = config.services.spese;
        in {
          options.services.spese = {
            enable = lib.mkEnableOption "Spese dashboard";
            package = lib.mkOption { type = lib.types.package; };
            port = lib.mkOption { type = lib.types.port; default = 8080; };
            fireflyURL = lib.mkOption { type = lib.types.str; };
            publicURL = lib.mkOption { type = lib.types.str; default = cfg.fireflyURL; };
            tokenFile = lib.mkOption {
              type = lib.types.str;
              description = "Absolute runtime path to a Firefly token outside the Nix store.";
            };
            tailscaleUser = lib.mkOption { type = lib.types.str; default = ""; };
          };
          config = lib.mkIf cfg.enable {
            systemd.services.spese = {
              description = "Spese dashboard";
              wantedBy = [ "multi-user.target" ];
              after = [ "network.target" ];
              environment = {
                SPESE_PORT = toString cfg.port;
                SPESE_TAILSCALE_USER = cfg.tailscaleUser;
                FIREFLY_BASE_URL = cfg.fireflyURL;
                FIREFLY_PUBLIC_URL = cfg.publicURL;
              };
              serviceConfig = {
                ExecStart = "${cfg.package}/bin/spese";
                LoadCredential = "firefly-token:${cfg.tokenFile}";
                Environment = "FIREFLY_TOKEN_FILE=%d/firefly-token";
                Restart = "on-failure";
                DynamicUser = true;
                ProtectSystem = "strict";
                ProtectHome = true;
                PrivateTmp = true;
                NoNewPrivileges = true;
                ProtectKernelTunables = true;
                ProtectKernelModules = true;
                ProtectControlGroups = true;
                RestrictNamespaces = true;
                RestrictRealtime = true;
                RestrictSUIDSGID = true;
                LockPersonality = true;
              };
            };
          };
        };
    };
}
