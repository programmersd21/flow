{ lib, buildGoModule }:

buildGoModule rec {
  pname = "flow";
  version = "1.2.0";

  src = ./.;

  # Recompute after any dependency change: run `nix build .#flow` and copy
  # the hash from the mismatch error (CI prints it the same way).
  vendorHash = "sha256-jkLNNASxhZ92B/4fd1VmMvmaM3lSgTdNdGiMjdeOKXQ=";

  subPackages = [ "cmd/flow" ];

  # Run the unit suite in the sandbox; only the CLI tests that need a real
  # network interface are skipped (see skipNetworkTest in cmd/flow/cli_test.go).
  doCheck = true;
  checkPhase = ''
    FLOW_SKIP_NETWORK_TESTS=1 go test ./...
  '';

  ldflags = [
    "-s"
    "-w"
    "-X main.version=${version}"
  ];

  meta = {
    description = "Real-time network bandwidth monitor for the terminal";
    homepage = "https://github.com/programmersd21/flow";
    license = lib.licenses.mit;
    mainProgram = "flow";
    platforms = lib.platforms.unix;
  };
}
