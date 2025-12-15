{
  description = "A simple Go package";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs = { self, nixpkgs }:
    let
      lastModifiedDate = self.lastModifiedDate or self.lastModified or "19700101";
      version = builtins.substring 0 8 lastModifiedDate;
      supportedSystems = [ "x86_64-linux" "x86_64-darwin" "aarch64-linux" "aarch64-darwin" ];
      forAllSystems = nixpkgs.lib.genAttrs supportedSystems;
      nixpkgsFor = forAllSystems (system: import nixpkgs { inherit system; });
    in
    {
      packages = forAllSystems (system:
        let
          pkgs = nixpkgsFor.${system};
          atlas = pkgs.stdenvNoCC.mkDerivation {
            pname = "atlas";
            version = "latest";
            src = pkgs.fetchurl {
              url =
                if pkgs.stdenv.isLinux && pkgs.stdenv.isx86_64 then
                  "https://release.ariga.io/atlas/atlas-linux-amd64-latest"
                else if pkgs.stdenv.isLinux && pkgs.stdenv.isAarch64 then
                  "https://release.ariga.io/atlas/atlas-linux-arm64-latest"
                else if pkgs.stdenv.isDarwin && pkgs.stdenv.isx86_64 then
                  "https://release.ariga.io/atlas/atlas-darwin-amd64-latest"
                else if pkgs.stdenv.isDarwin && pkgs.stdenv.isAarch64 then
                  "https://release.ariga.io/atlas/atlas-darwin-arm64-latest"
                else
                  throw "Unsupported system for Atlas: ${system}";
              sha256 = "sha256-7ZwOvJCPpc1rijdZZPqreisUomXIXhBDJCK0ScsWjtI";
            };
            dontUnpack = true;
            installPhase = ''
              mkdir -p $out/bin
              install -m755 $src $out/bin/atlas
            '';
          };
        in
        {
          foodiary = pkgs.buildGoModule {
            pname = "foodiary";
            inherit version;
            src = ./.;
            subPackages = [ "cmd/web" ];
            vendorHash = null;
          };

          atlas = atlas;
        });

      devShells = forAllSystems (system:
        let
          pkgs = nixpkgsFor.${system};
          atlas = self.packages.${system}.atlas;
        in
        {
          default = pkgs.mkShell {
            buildInputs = with pkgs; [
              go
              gopls
              godef
              gotools
              go-tools
              nodePackages.prettier
              prettier-plugin-go-template
              nodejs_24
              atlas
            ];
          };
        });

      defaultPackage = forAllSystems (system: self.packages.${system}.foodiary);
    };
}
