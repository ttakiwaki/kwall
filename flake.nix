{
  description = "kitty wallpaper changer";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs/nixpkgs-unstable";
  };

  outputs =
    { self, nixpkgs }:
    let
      supportedSystems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
      ];
      forEachSupportedSystem =
        f:
        nixpkgs.lib.genAttrs supportedSystems (
          system:
          f {
            pkgs = import nixpkgs { inherit system; };
          }
        );
    in
    {
      packages = forEachSupportedSystem (
        { pkgs }:
        {
          default = pkgs.buildGoModule {
            pname = "kwall";
            version = self.shortRev or "dev";
            src = ./.;
            vendorHash = null;
            doCheck = false;
            ldflags = [
              "-s"
              "-w"
              "-X main.version=${self.shortRev or "dev"}"
            ];
          };
        }
      );
    };
}
