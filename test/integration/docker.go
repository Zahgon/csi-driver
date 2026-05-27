//go:build integration

package integration

const dockerExecutable = "docker"

func DockerBuild(imageName string, dir string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func DockerSave(imageName string, output string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func DockerRun(imageName string, envs []string, argv []string, privileged bool) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func runCmd(name string, args ...string) (string, error) { _ = "STUB: not implemented"; return "", nil }

func runCmdWithStdin(stdin string, name string, args ...string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}
