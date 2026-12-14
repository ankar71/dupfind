package main

// version identifies development builds unless replaced at link time using
// -ldflags "-X main.version=TAG". Release builds preserve the verified Git tag;
// the running application never needs Git or another external helper.
var version = "dev"
