// Command team manages project domains and checks local Claude Code teams offline.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const usage = `team domains init [--apply 文件.json|-] | list | index [--check] [--with-ui ID ...]
team domains create ID --name 名称 --scope 职责 [--kind business|platform] [--owns ...] [--provides ...] [--depends-on ...]
team domains update ID [同上] | archive ID | restore ID
team check TEAM [--plan-acceptance ID | --acceptance ID | --complete | --wait-complete 秒] [--baseline 文件] [--snapshot 文件]`

func main() {
	args := os.Args[1:]
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" || (len(args) > 1 && (args[1] == "--help" || args[1] == "-h")) {
		fmt.Println(usage)
		return
	}
	var err error
	switch args[0] {
	case "domains":
		bin, e := os.Executable()
		if e != nil {
			err = e
			break
		}
		folder := filepath.Dir(bin)
		project := "."
		if filepath.Base(folder) == "team" && filepath.Base(filepath.Dir(folder)) == ".claude" {
			project = filepath.Dir(filepath.Dir(folder))
		}
		err = domains(project, args[1:], os.Stdin)
	case "check":
		err = checkTeam(args[1:])
	default:
		err = errors.New(usage)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func decode(data []byte, target any) error {
	return json.Unmarshal(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf}), target)
}
func encode(value any) ([]byte, error) {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.SetIndent("", "  ")
	err := e.Encode(value)
	return b.Bytes(), err
}

// Stage writes next to the destination. A hard link publishes a complete
// snapshot without replacing a file written by a concurrent process.
func save(path string, data []byte, exclusive bool) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".team-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	err = errors.Join(err, f.Close())
	if err != nil {
		return err
	}
	if !exclusive {
		return os.Rename(f.Name(), path)
	}
	err = os.Link(f.Name(), path)
	if err == nil || errors.Is(err, os.ErrExist) {
		return err
	}
	// Removable filesystems may not support hard links.
	out, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = out.Write(data)
	err = errors.Join(err, out.Close())
	if err != nil {
		os.Remove(path)
	}
	return err
}

// A list consumes values up to the next option. An empty list clears the field.
type options map[string][]string

func parse(args []string, spec map[string]string) (options, error) {
	opts := options{}
	for len(args) > 0 {
		arg := args[0]
		args = args[1:]
		key, v, inline := strings.Cut(arg, "=")
		mode, ok := spec[key]
		if !ok {
			return nil, fmt.Errorf("未知参数 %s", arg)
		}
		if inline {
			args = append([]string{v}, args...)
		}
		values := []string{}
		if mode != "flag" {
			for len(args) > 0 && !strings.HasPrefix(args[0], "--") {
				if strings.TrimSpace(args[0]) == "" {
					return nil, fmt.Errorf("%s 不能含空值", key)
				}
				values = append(values, args[0])
				args = args[1:]
				if mode != "list" {
					break
				}
			}
			if len(values) == 0 && mode != "list" {
				return nil, fmt.Errorf("%s 缺少值", key)
			}
		}
		if mode == "repeat" {
			values = append(opts[key], values...)
		}
		opts[key] = values
	}
	return opts, nil
}
func (o options) value(key string) string {
	if len(o[key]) == 0 {
		return ""
	}
	return o[key][0]
}
func (o options) has(key string) bool { _, ok := o[key]; return ok }
