{ lib, buildGoModule }:

buildGoModule rec {
  pname = "flow";
  version = "0.4.4";

  src = ./.;

  vendorHash = "sha256-NCBYfhmIeywT1uuwvEpBKiGj94/7f1fadRHgv2SSu8w=";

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
