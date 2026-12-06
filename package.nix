{ lib, buildGoModule }:

buildGoModule rec {
  pname = "flow";
  version = "0.4.4";

  src = ./.;

  # Placeholder replaced with the hash printed by `nix build` (see CI).
  vendorHash = lib.fakeHash;

  subPackages = [ "cmd/flow" ];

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
