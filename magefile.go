//go:build mage
// +build mage

/*
   # Upgrade instructions

   When syncing to new builds, if go insists on running go mod tidy
   this will break the build. Instead figure out which module it wants
   to update

   cd build/velociraptor
   /home/mic/projects/velociraptor-legacy-build/build/go/go/bin/go list -m all

*/

package main

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/magefile/mage/sh"
)

type mutation struct {
	// Copy files
	From, To string

	// Go Replace by regex
	Match, MatchRE, Replace, Glob string

	DeleteGlob string

	// If this is specified we replace the file in From with the one
	// in the specified commit.
	Commit string
}

type DependencyGithub struct {
	Repo   string
	Branch string
	Commit string
	Depth  string
	Tags   []string
}

var (
	deps = []DependencyGithub{
		{
			Repo:   "https://github.com/Velocidex/WinPmem",
			Depth:  "100",
			Commit: "f59d776a3defc6aa869fdcb0bbe3aafe39ee1a55",
		},
		{Repo: "https://github.com/Velocidex/evtx"},
		{Repo: "https://github.com/Velocidex/go-ese"},
		{Repo: "https://github.com/Velocidex/go-ewf"},
		{Repo: "https://github.com/Velocidex/go-ext4"},
		{Repo: "https://github.com/Velocidex/etw"},
		{Repo: "https://github.com/Velocidex/go-fat"},
		{Repo: "https://github.com/Velocidex/zip"},
		{Repo: "https://github.com/Velocidex/go-mscfb"},
		{Repo: "https://github.com/Velocidex/go-vhdx"},
		{Repo: "https://github.com/Velocidex/go-pe"},
		{Repo: "https://github.com/Velocidex/go-vmdk"},
		{Repo: "https://github.com/Velocidex/go-yara"},
		{Repo: "https://github.com/Velocidex/oleparse"},
		{
			Repo:   "https://github.com/Velocidex/ordereddict",
			Depth:  "20",
			Commit: "6857b08b4dabd7f8e2704c06a6f32adab71f0c9c",
		},
		{
			Repo:   "https://github.com/Velocidex/vfilter",
			Branch: "legacy",
		},
		{Repo: "https://github.com/Velocidex/go-ntfs"},
		{
			Repo:   "https://github.com/Velocidex/vtypes",
			Depth:  "20",
			Commit: "b85936486574e23908097a7e4f78ffe993bc9cd4",
		},
		{Repo: "https://github.com/Velocidex/disklru"},
		{Repo: "https://github.com/Velocidex/ttlcache"},
		{Repo: "https://github.com/sebdah/goldie"},
		{
			Repo:   "https://github.com/Velocidex/velociraptor",
			Branch: "v0.77-release",
			// Branch: "master",
			Tags: []string{"v0.77.3"},
		},
	}

	// The Version of Go to use that still works on legacy systems.
	golang_url = "https://go.dev/dl/go1.20.14.linux-amd64.tar.gz"

	// Transform the codebase so it can build
	mutations = []mutation{
		{From: "../patches/go.mod", To: "velociraptor/go.mod"},
		{From: "../patches/go.sum", To: "velociraptor/go.sum"},
		{From: "../patches/etw/go.mod", To: "etw/go.mod"},
		{From: "../patches/etw/go.sum", To: "etw/go.sum"},
		{From: "../patches/vfilter/go.mod", To: "vfilter/go.mod"},
		{From: "../patches/vfilter/go.sum", To: "vfilter/go.sum"},

		{From: "../patches/evtx/go.mod", To: "evtx/go.mod"},
		{From: "../patches/evtx/go.sum", To: "evtx/go.sum"},

		{From: "../patches/go-fat/go.mod", To: "go-fat/go.mod"},
		{From: "../patches/go-fat/go.sum", To: "go-fat/go.sum"},

		{From: "../patches/go-pe/go.mod", To: "go-pe/go.mod"},
		{From: "../patches/go-pe/go.sum", To: "go-pe/go.sum"},

		{From: "../patches/disklru/go.mod", To: "disklru/go.mod"},
		{From: "../patches/disklru/go.sum", To: "disklru/go.sum"},

		{From: "../patches/go-ewf/go.mod", To: "go-ewf/go.mod"},
		{From: "../patches/go-ewf/go.sum", To: "go-ewf/go.sum"},

		{DeleteGlob: "ttlcache/*_test.go"},
		{From: "../patches/ttlcache/go.mod", To: "ttlcache/go.mod"},
		{From: "../patches/ttlcache/go.sum", To: "ttlcache/go.sum"},

		// Remove interactive config generation.
		{DeleteGlob: "velociraptor/tools/survey/*.go"},

		// Documentation service, LSP and memcache are not needed.
		{DeleteGlob: "velociraptor/services/docs/*.go"},
		{DeleteGlob: "velociraptor/services/lsp/*.go"},
		{DeleteGlob: "velociraptor/file_store/memcache/*.go"},
		{From: "../patches/velociraptor/file_store/memcache/compat.go",
			To: "velociraptor/file_store/memcache/compat.go"},
		{From: "../patches/velociraptor/docs_manager.go",
			To: "velociraptor/services/docs/docs_manager.go"},
		{DeleteGlob: "velociraptor/services/lsp/*.go"},
		{From: "../patches/velociraptor/services/lsp/api.go",
			To: "velociraptor/services/lsp/api.go"},

		// Completely remove the hunt dispatcher
		{DeleteGlob: "velociraptor/services/hunt_dispatcher/*.go"},
		{From: "../patches/velociraptor/services/hunt_dispatcher/compat.go",
			To: "velociraptor/services/hunt_dispatcher/compat.go"},

		// Remove the ssh, s3 accessors.
		{DeleteGlob: "velociraptor/accessors/ssh/*.go"},
		{From: "../patches/velociraptor/accessors/ssh.go",
			To: "velociraptor/accessors/ssh/ssh.go"},
		{DeleteGlob: "velociraptor/accessors/s3/*.go"},
		{From: "../patches/velociraptor/accessors/s3.go",
			To: "velociraptor/accessors/s3/s3.go"},

		// The wmi plugins are required so we pin to the last working
		// version.
		{From: "../patches/velociraptor/vql/windows/wmi/parse/parse.go",
			To: "velociraptor/vql/windows/wmi/parse/parse.go"},
		{From: "velociraptor",
			To:     "vql/windows/wmi/wmi.go",
			Commit: "v0.77.3"},

		{From: "velociraptor", To: "services/writeback/", Commit: "v0.77.3"},

		// Remove the artifact verifier
		{From: "../patches/velociraptor/services/repository/errors.go",
			To: "velociraptor/services/repository/errors.go"},
		{From: "../patches/velociraptor/services/repository/reformat.go",
			To: "velociraptor/services/repository/reformat.go"},
		{From: "../patches/velociraptor/services/launcher/verifier.go",
			To: "velociraptor/services/launcher/verifier.go"},

		// Compatibility layer for yaml migration.
		{From: "../patches/velociraptor/utils/yaml/compat.go",
			To: "velociraptor/utils/yaml/compat.go"},
		{From: "velociraptor", To: "utils/yaml.go", Commit: "v0.77.3"},
		{From: "velociraptor", To: "utils/yaml/nodes.go", Commit: "v0.77.3"},

		// Pin the grpc_client to the last working version. It is not really used.
		{From: "velociraptor", To: "grpc_client", Commit: "v0.77.3"},

		// Remove plugins which are hard to maintain going forward
		{DeleteGlob: "velociraptor/vql/tools/{gcs_upload.go,sftp_upload.go,s3_upload_minio.go}"},
		{DeleteGlob: "velociraptor/vql/linux/ebpf/*.go"},
		{DeleteGlob: "velociraptor/vql/golang/verify.go"},
		{DeleteGlob: "velociraptor/vql/server/elastic.go"},
		{DeleteGlob: "velociraptor/vql/tools/index/*.go"},
		{DeleteGlob: "velociraptor/vql/parsers/journald/*.go"},

		// Remove the unified logs parser.
		{DeleteGlob: "velociraptor/vql/parsers/unified_logs/*.go"},
		{From: "../patches/velociraptor/vql/parsers/unified_logs/doc.go",
			To: "velociraptor/vql/parsers/unified_logs/doc.go"},

		// Remove leveldb parser
		{From: "../patches/velociraptor/vql/parsers/leveldb.go",
			To: "velociraptor/vql/parsers/leveldb.go"},

		{DeleteGlob: "velociraptor/vql/server/orgs/*.go"},
		{DeleteGlob: "velociraptor/vql_plugins/server.go"},

		// Completely remove the API, frontend server and GUI
		{DeleteGlob: "velociraptor/api/*.go"},
		{From: "../patches/velociraptor/api/api.go",
			To: "velociraptor/api/api.go"},

		// Stub for org redirection
		{From: "../patches/velociraptor/vql/orgs/redirect.go",
			To: "velociraptor/vql/orgs/redirect.go"},

		{From: "../patches/velociraptor/vql/parsers/journald/doc.go",
			To: "velociraptor/vql/parsers/journald/doc.go"},
		{From: "velociraptor", To: "vql/parsers/yaml.go", Commit: "v0.77.3"},
		{From: "velociraptor", To: "services/journal/", Commit: "v0.77.3"},

		{From: "../patches/velociraptor/vql/tools/index/index.go",
			To: "velociraptor/vql/tools/index/index.go"},

		{From: "../patches/velociraptor/ebpf.go",
			To: "velociraptor/vql/linux/ebpf/ebpf.go"},

		// Remove command line tools that are not needed.
		{DeleteGlob: "velociraptor/bin/{mcp,golden,users,grant,lsp}.go"},
		{From: "velociraptor",
			To:     "bin/panic.go",
			Commit: "v0.77.3"},

		{DeleteGlob: "velociraptor/vql/common/yarax.go"},
		{Glob: "velociraptor/vql/psutils/*.go",
			Match:   "github.com/shirou/gopsutil/v4",
			Replace: "github.com/shirou/gopsutil/v3"},
		{Glob: "velociraptor/bin/installer_windows.go",
			Match:   "windows.SetDefaultDllDirectories(windows.LOAD_LIBRARY_SEARCH_SYSTEM32)",
			Replace: "_ = windows.SetDefaultDllDirectories"},

		{Glob: "velociraptor/api/csrf.go",
			Match:   "filippo.io/csrf/gorilla",
			Replace: "github.com/gorilla/csrf"},

		// Downconvert newer protobuf generated files to older
		// constructs.
		{Glob: "velociraptor/**/*.pb.go",
			MatchRE: `(?i)unsafe.Slice\(unsafe.StringData\(([_a-z]+)\), len\([_a-z]+\)\)`,
			Replace: "[]byte($1)"},

		{Glob: "velociraptor/**/*.pb.go",
			MatchRE: `unsafe "unsafe"`,
			Replace: ""},

		{Glob: "velociraptor/**/*.pb.go",
			MatchRE: `(?i)const ([_a-z]+_rawDesc) =`,
			Replace: "var $1 ="},

		{From: "../patches/survey.go", To: "velociraptor/tools/survey/survey.go"},
		{From: "../patches/compat.go", To: "velociraptor/utils/compat.go"},
		{From: "../patches/velociraptor/utils/tempfile/mktemp_windows.go",
			To: "velociraptor/utils/tempfile/mktemp_windows.go"},
		{From: "../patches/json/validator.go", To: "velociraptor/tools/json/validator.go"},
		{Glob: "*/go.mod", Match: "go 1.2", Replace: "// "},
		{Glob: "WinPmem/go-winpmem/go.mod", Match: "go 1.2", Replace: "// go 1.2"},

		// Pin go-ese dependencies.
		{From: "../patches/go-ese/go.mod", To: "go-ese/go.mod"},
		{From: "../patches/go-ese/go.sum", To: "go-ese/go.sum"},

		// Make the version as the legacy version
		{Glob: "velociraptor/constants/constants.go",
			MatchRE: `(PROGRAM_NAME += +"[^"]+)"`,
			Replace: `$1-legacy"`},
	}
)

func installGo() error {
	dst := "go"

	stat, err := os.Lstat(dst)
	if err == nil && stat.Mode().IsDir() {
		return nil
	}

	resp, err := http.Get(golang_url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	gzr, err := gzip.NewReader(resp.Body)
	if err != nil {
		return err
	}
	defer gzr.Close()

	tr := tar.NewReader(gzr)
	for {
		header, err := tr.Next()

		switch {
		case err == io.EOF:
			return nil

		case err != nil:
			return err

		case header == nil:
			continue
		}

		target := filepath.Join(dst, header.Name)

		// check the file type
		switch header.Typeflag {

		// if its a dir and it doesn't exist create it
		case tar.TypeDir:
			err := os.MkdirAll(target, 0755)
			if err != nil {
				return err
			}

		case tar.TypeReg:
			fmt.Printf("Creating %v (%v bytes)\n", target, header.Size)
			f, err := os.OpenFile(target, os.O_CREATE|os.O_RDWR, os.FileMode(header.Mode))
			if err != nil {
				return err
			}

			_, err = io.Copy(f, tr)
			if err != nil {
				return err
			}

			f.Close()

			err = os.Chmod(target, os.FileMode(header.Mode))
			if err != nil {
				return err
			}
		}
	}
}

func replace_string_in_file(filename string, old string, new string) error {
	read, err := ioutil.ReadFile(filename)
	if err != nil {
		return err
	}
	newContents := strings.Replace(string(read), old, new, -1)
	return ioutil.WriteFile(filename, []byte(newContents), 0644)
}

func replace_regex_in_file(filename string, old string, new string) error {
	read, err := ioutil.ReadFile(filename)
	if err != nil {
		return err
	}

	old_re, err := regexp.Compile(old)
	if err != nil {
		return err
	}

	newContents := old_re.ReplaceAllString(string(read), new)
	return ioutil.WriteFile(filename, []byte(newContents), 0644)
}

func maybeClone(dep DependencyGithub) error {
	base := filepath.Base(dep.Repo)
	_, err := os.Lstat(base)
	if err == nil {
		return nil
	}

	branch := "master"
	if dep.Branch != "" {
		branch = dep.Branch
	}

	depth := dep.Depth
	if depth == "" {
		depth = "1"
	}

	err = sh.RunV("git", "clone", "--depth", depth,
		"--single-branch", "-b", branch, dep.Repo)
	if err != nil {
		return err
	}

	closer, err := Cwd(filepath.Base(dep.Repo))
	if err != nil {
		return err
	}
	defer closer()

	for _, t := range dep.Tags {
		err = sh.RunV("git", "fetch", "origin", "tag", t, "--no-tags")
		if err != nil {
			return err
		}
	}

	if dep.Commit == "" {
		return nil
	}

	return sh.RunV("git", "checkout", dep.Commit)
}

func copyOutput() error {
	basepath, pattern := doublestar.SplitPattern("./output/velociraptor*.exe")
	fsys := os.DirFS(basepath)
	matches, err := doublestar.Glob(fsys, pattern)
	if err != nil {
		return err
	}

	for _, match := range matches {
		filename := filepath.Join(basepath, match)
		ext := filepath.Ext(filename)
		bare := strings.TrimSuffix(filename, ext)
		base := filepath.Base(bare)
		dst := "../../output/" + base + "-legacy" + ext
		fmt.Printf("Replacing %v in %v\n", filename, dst)
		err := sh.Copy(dst, filename)
		if err != nil {
			return err
		}
	}
	return nil
}

func Build() error {
	err := os.MkdirAll("build", 0700)
	if err != nil {
		return err
	}

	closer, err := Cwd("build")
	if err != nil {
		return err
	}
	defer closer()

	err = installGo()
	if err != nil {
		return err
	}

	for _, dep := range deps {
		err = maybeClone(dep)
		if err != nil {
			return err
		}
	}

	for _, m := range mutations {
		if m.Commit != "" {
			closer, err := Cwd(m.From)
			if err != nil {
				return err
			}
			fmt.Printf("Checking out %v/%v from %v\n", m.From, m.To, m.Commit)
			err = sh.RunV("git", "checkout", "tags/"+m.Commit, "--", m.To)
			if err != nil {
				return err
			}
			closer()
			continue
		}

		if m.From != "" {
			fmt.Printf("Copying %v to %v\n", m.From, m.To)
			basedir := filepath.Dir(m.To)
			os.MkdirAll(basedir, 0755)

			err := sh.Copy(m.To, m.From)
			if err != nil {
				return err
			}
			continue
		}

		if m.DeleteGlob != "" {
			basepath, pattern := doublestar.SplitPattern(m.DeleteGlob)
			fsys := os.DirFS(basepath)
			matches, err := doublestar.Glob(fsys, pattern)
			if err != nil {
				return err
			}

			for _, match := range matches {
				filename := filepath.Join(basepath, match)
				fmt.Printf("Deleting %v in %v\n", m.Match, filename)
				err = os.Remove(filename)
				if err != nil {
					return err
				}
			}
		}

		if m.Glob != "" {
			basepath, pattern := doublestar.SplitPattern(m.Glob)
			fsys := os.DirFS(basepath)
			matches, err := doublestar.Glob(fsys, pattern)
			if err != nil {
				return err
			}

			for _, match := range matches {
				filename := filepath.Join(basepath, match)

				if m.Match != "" {
					fmt.Printf("Replacing %v in %v\n", m.Match, filename)
					err = replace_string_in_file(filename, m.Match, m.Replace)
					if err != nil {
						return err
					}
				} else if m.MatchRE != "" {
					fmt.Printf("Replacing %v in %v\n", m.Match, filename)
					err = replace_regex_in_file(filename, m.MatchRE, m.Replace)
					if err != nil {
						return err
					}
				}
			}
		}

	}

	// Build steps
	err = os.Chdir("velociraptor")
	if err != nil {
		return err
	}

	env := make(map[string]string)
	env["PATH"] = "../go/go/bin/:" + os.Getenv("PATH")
	env["GOPATH"] = ""

	go_path, err := filepath.Abs("../go/go/bin/go")
	if err != nil {
		return err
	}
	env["MAGEFILE_GOCMD"] = go_path
	env["MAGEFILE_VERBOSE"] = "1"

	err = sh.RunWithV(env, go_path, "version")
	if err != nil {
		return err
	}

	err = sh.RunWithV(env, go_path, "run", "-v", "./make.go", "windows")
	if err != nil {
		return err
	}

	err = sh.RunWithV(env, go_path, "run", "-v", "./make.go", "windowsx86")
	if err != nil {
		return err
	}

	err = copyOutput()
	if err != nil {
		return err
	}

	return nil
}

func Cwd(path string) (func(), error) {
	abs_path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	err = os.Chdir(abs_path)
	if err != nil {
		return nil, err
	}

	return func() {
		os.Chdir(cwd)
	}, nil
}
