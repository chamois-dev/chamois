{
  description = "DevShell for chamois";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    {
      self,
      nixpkgs,
    }:
    let
      system = "x86_64-linux";
      pkgs = import nixpkgs { inherit system; };
    in
    {
      devShells.${system}.default = pkgs.mkShell {
        buildInputs = with pkgs; [
          bibtex-tidy
          bun
          go
          just
          mermaid-cli
          openjdk
          python3
        ];
      };
    };
}
