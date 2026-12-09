{
  description = "Dev tools newer than nixpkgs ships";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

  outputs =
    { nixpkgs, ... }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
    in
    {
      packages = forAllSystems (pkgs: rec {
        protoc-gen-connect-go = pkgs.protoc-gen-connect-go.overrideAttrs (
          final: _: {
            # renovate: datasource=github-releases depName=connectrpc/connect-go
            version = "2.1.0";
            src = pkgs.fetchFromGitHub {
              owner = "connectrpc";
              repo = "connect-go";
              tag = "v${final.version}";
              hash = "sha256-2DAZLQ+w/MlZ4e7vJh357UddFVJhCflSond6gjtpMqY=";
            };
            vendorHash = "sha256-0XmH9V7Bbuzj//87Ev6KRy6ijsgh7K6JRhhM5WY7K38=";
            # v2 tests are not run: the nixpkgs skip list targets v1 timing tests
            doCheck = false;
          }
        );

        protoc-gen-es = pkgs.protoc-gen-es.overrideAttrs (
          final: prev: {
            # renovate: datasource=github-releases depName=bufbuild/protobuf-es
            version = "2.17.0";
            src = pkgs.fetchFromGitHub {
              owner = "bufbuild";
              repo = "protobuf-es";
              tag = "v${final.version}";
              hash = "sha256-wRqWHccLk1DLGxTpNtGsng634/N2xuDy6cmhYOFc6dA=";
              postFetch = ''
                ${pkgs.lib.getExe pkgs.npm-lockfile-fix} $out/package-lock.json
              '';
            };
            npmDeps = pkgs.fetchNpmDeps {
              inherit (final) src;
              name = "${final.pname}-${final.version}-npm-deps";
              hash = "sha256-bRPWz8wvekGrI/bxaqXZQDE4sQxpMYQmGdwwLblDbPo=";
            };
            # nixpkgs' postInstall copies the ts4.* and ts5.* compat workspaces but not ts6.*, leaving dangling symlinks
            postInstall = prev.postInstall + ''
              rm -rf $out/lib/node_modules/protobuf-es/node_modules/ts6.*
              cp -rL node_modules/ts6.* $out/lib/node_modules/protobuf-es/node_modules/
            '';
          }
        );

        protoforge = pkgs.buildGoModule (final: {
          pname = "protoforge";
          # renovate: datasource=github-releases depName=hilmoo/protoforge
          version = "0.0.9";
          src = pkgs.fetchFromGitHub {
            owner = "hilmoo";
            repo = "protoforge";
            tag = "v${final.version}";
            hash = "sha256-bPrs94rf7EpXU6cwHHDmi/M/4fyRbd9autVA0wABosU=";
          };
          vendorHash = "sha256-fnB/cVgbZ84nrEK0dSP6Gxa0t1l7l4/kHW9+KpB0QCc=";
          subPackages = [ "cmd/protoforge" ];
          env.CGO_ENABLED = 0;
          ldflags = [
            "-s"
            "-w"
            "-X main.version=${final.version}"
          ];
          meta.mainProgram = "protoforge";
        });
      });
    };
}
