{
  description = "dellad - A daemon tool for consuming opencollection documents and running as a mock server";

  inputs = {
    nixpkgs.url = "nixpkgs/nixos-25.11"; # Latest stable channel (Xantusia)
  };

  outputs = { self, nixpkgs }:
    let
      # System types to support
      supportedSystems = [ "x86_64-linux" "aarch64-linux" "x86_64-darwin" "aarch64-darwin" ];
      
      # Helper function to generate an attribute set for each supported system
      forAllSystems = nixpkgs.lib.genAttrs supportedSystems;
      
      # Import nixpkgs for each system
      pkgs = forAllSystems (system: import nixpkgs {
        inherit system;
      });
    in
    {
      devShells = forAllSystems (system:
        let
          pkgs' = pkgs.${system};
        in
        {
          default = pkgs'.mkShell {
            buildInputs = with pkgs'; [
              # Go (latest from nixpkgs)
              go
              
              # gRPC and Protocol Buffers
              protobuf
              grpcurl
              
              # gRPC generators for Go
              protoc-gen-go
              protoc-gen-go-grpc
              
              # Task (taskfile)
              go-task
            ];

            shellHook = ''
              echo "🚀 dellad development environment"
              echo "Go version: $(go version)"
              echo "protoc version: $(protoc --version)"
              echo "task version: $(go-task --version)"
            '';
          };
        }
      );
    };
}
