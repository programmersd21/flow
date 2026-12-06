{ lib, buildGoModule }:

buildGoModule rec {
  pname = "flow";
  version = "0.4.4";

  src = ./.;

  vendorHash = "sha256-NCBYfhmIeywT1uuwvEpBKiGj94/7f1fadRHgv2SSu8w=";

  subPackages = [ "cmd/flow" ];

  # CLI tests need a real network interface, which the Nix sandbox lacks.
  doCheck = false;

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
