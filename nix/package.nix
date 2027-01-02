{
    self,
    buildGo127Module,
}:
let
    rev = self.shortRev or self.dirtyShortRev;
in
buildGo127Module (finalAttrs: {
    pname = "lazynet";
    version = "1.1.0+${rev}";
    src = ../.;

    vendorHash = "sha256-gaL5jkZeT9PI0qjwkBcXFg48O4eXknsMHOdLscula9Y=";

    env = {
        CGO_ENABLED = 0;
    };

    ldflags = [
        "-s"
        "-w"
        "-X main.version=${finalAttrs.version}"
    ];
})
