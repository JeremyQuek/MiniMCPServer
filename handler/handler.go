package main

import (
	"log"
	"os"
	"syscall"
)

var sandBoxEnv = os.Getenv("SANDBOX")

// Everything outside ROOT is unreadable and unwritable, except the system
// folders commands need in order to start. Later rules override earlier ones.
const profile = `(version 1)
(allow default)
(deny file-read* file-write*)
(allow file-read-metadata)
(allow file-read*
  (literal "/")
  (subpath "/System")
  (subpath "/usr")
  (subpath "/bin")
  (subpath "/opt/homebrew")
  (subpath "/Library/Developer/CommandLineTools")
  (subpath "/private/var/db/dyld")
  (subpath "/dev"))
(allow file-write* (subpath "/dev"))
(allow file-read* file-write* (subpath (param "ROOT")))`

func main() {
	if err := os.Chdir(sandBoxEnv); err != nil {
		log.Fatal("chdir: ", err)
	}

	argv := append([]string{
		"sandbox-exec", "-D", "ROOT=" + sandBoxEnv, "-p", profile,
	}, os.Args[1:]...)

	err := syscall.Exec("/usr/bin/sandbox-exec", argv, os.Environ())
	log.Fatal("exec: ", err)
}
