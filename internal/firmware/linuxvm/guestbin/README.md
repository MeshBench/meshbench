The guest agent, built here by `go generate ./internal/firmware/linuxvm` and
embedded in the binary. Never committed: the release build generates it before
it compiles. A build without it still compiles, and says under Setup that it
cannot assemble the Linux VM.
