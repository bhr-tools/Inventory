{
  description = "Inventory — where every part and tool lives, box by box";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
    kit = {
      url = "github:bhr-tools/kit";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs = { self, nixpkgs, flake-utils, kit }:
    let
      # Supported systems
      supportedSystems = [ "x86_64-linux" "aarch64-linux" ];

      # Package definitions per architecture
      systemOutputs = flake-utils.lib.eachSystem supportedSystems (system:
        let
          pkgs = import nixpkgs { inherit system; };
        in
        {
          packages = rec {
            inventory = pkgs.buildGoModule {
              pname = "inventory";
              version = "0.1.0";
              src = ./.;

              subPackages = [ "cmd/server" ];
              vendorHash = null;

              postInstall = ''
                if [ -f "$out/bin/server" ]; then
                  mv "$out/bin/server" "$out/bin/inventory"
                fi
              '';

              meta = with pkgs.lib; {
                description = "Inventory — where every part and tool lives, box by box";
                homepage = "https://github.com/bhr-tools/Inventory";
                license = licenses.mit;
                mainProgram = "inventory";
              };
            };
            default = inventory;
          };

          apps = rec {
            inventory = flake-utils.lib.mkApp {
              drv = self.packages.${system}.inventory;
              name = "inventory";
            };
            default = inventory;
          };

          devShells.default = pkgs.mkShell {
            buildInputs = with pkgs; [
              go
              gopls
              sqlite
            ];
          };
        }
      );

      # Multi-instance NixOS module, shared by the apps (kit/nix/app-module.nix).
      nixosModule = kit.lib.mkAppModule {
        name = "inventory";
        title = "Inventory";
        package = pkgs: self.packages.${pkgs.stdenv.hostPlatform.system}.default;
        dataDir = name: if name == "default" || name == "perso" then "/var/lib/inventory" else "/var/lib/inventory-${name}";
      };
    in
    systemOutputs // {
      nixosModules.default = nixosModule;
      nixosModules.inventory = nixosModule;
      overlays.default = final: prev: {
        inventory = self.packages.${final.stdenv.hostPlatform.system}.default;
      };
    };
}
