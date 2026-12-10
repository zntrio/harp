// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package engine

import (
	"bytes"
	"encoding/base64"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"zntr.io/harp/v2/pkg/template/files"
)

// errWriter fails every write.
type errWriter struct{}

func (errWriter) Write([]byte) (int, error) { return 0, errors.New("boom") }

func Test_NewContext(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		ctx := NewContext()
		assert.Equal(t, "root", ctx.Name())
		assert.True(t, ctx.StrictMode())
		left, right := ctx.Delims()
		assert.Equal(t, "{{", left)
		assert.Equal(t, "}}", right)
		assert.Empty(t, ctx.SecretReaders())
		assert.Nil(t, ctx.Values())
		assert.Nil(t, ctx.Files())
	})

	t.Run("options", func(t *testing.T) {
		vals := Values{"k": "v"}
		fl := Files{"a": []byte("x")}
		reader := func(string) (map[string]any, error) { return nil, nil }
		ctx := NewContext(
			WithName("tpl"),
			WithStrictMode(false),
			WithDelims("[[", "]]"),
			WithSecretReaders(reader),
			WithValues(vals),
			WithFiles(fl),
		)
		assert.Equal(t, "tpl", ctx.Name())
		assert.False(t, ctx.StrictMode())
		left, right := ctx.Delims()
		assert.Equal(t, "[[", left)
		assert.Equal(t, "]]", right)
		assert.Len(t, ctx.SecretReaders(), 1)
		assert.Equal(t, vals, ctx.Values())
		assert.Equal(t, fl, ctx.Files())
	})

	t.Run("WithSecretReaders empty is no-op", func(t *testing.T) {
		ctx := NewContext(WithSecretReaders())
		assert.Empty(t, ctx.SecretReaders())
	})
}

func Test_Errors(t *testing.T) {
	assert.Equal(t, `"k" is not a table`, ErrNoTable{Key: "k"}.Error())
	assert.Equal(t, `"k" is not a value`, ErrNoValue{Key: "k"}.Error())
}

func Test_Values_YAML(t *testing.T) {
	v := Values{"name": "harp", "count": 1}
	out, err := v.YAML()
	assert.NoError(t, err)
	assert.Contains(t, out, "name: harp")
}

func Test_Values_AsMap(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		var v Values
		m := v.AsMap()
		assert.NotNil(t, m)
		assert.Empty(t, m)
	})

	t.Run("non empty", func(t *testing.T) {
		v := Values{"k": "v"}
		assert.Equal(t, map[string]any(v), v.AsMap())
	})
}

func Test_Values_Encode(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		buf := &bytes.Buffer{}
		assert.NoError(t, Values{"k": "v"}.Encode(buf))
		assert.Contains(t, buf.String(), "k: v")
	})

	t.Run("write error", func(t *testing.T) {
		err := Values{"k": "v"}.Encode(errWriter{})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to write encoded values to writer")
	})
}

func Test_SecretReaders(t *testing.T) {
	t.Run("first succeeds", func(t *testing.T) {
		readers := []SecretReaderFunc{
			func(string) (map[string]any, error) { return nil, errors.New("nope") },
			func(string) (map[string]any, error) { return map[string]any{"k": "v"}, nil },
		}
		out, err := SecretReaders(readers)("path")
		assert.NoError(t, err)
		assert.Equal(t, map[string]any{"k": "v"}, out)
	})

	t.Run("all fail", func(t *testing.T) {
		readers := []SecretReaderFunc{
			func(string) (map[string]any, error) { return nil, errors.New("nope") },
		}
		_, err := SecretReaders(readers)("path")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "no value found")
	})

	t.Run("empty readers", func(t *testing.T) {
		_, err := SecretReaders(nil)("path")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "no value found")
	})
}

func Test_Files(t *testing.T) {
	fl := Files{"dir/a.txt": []byte("line1\nline2"), "b.txt": []byte("solo")}

	t.Run("NewFiles", func(t *testing.T) {
		nf := NewFiles([]*files.BufferedFile{{Name: "x", Data: []byte("y")}})
		assert.Equal(t, Files{"x": []byte("y")}, nf)
	})

	t.Run("GetBytes existing", func(t *testing.T) {
		assert.Equal(t, []byte("solo"), fl.GetBytes("b.txt"))
	})

	t.Run("GetBytes missing", func(t *testing.T) {
		assert.Equal(t, []byte{}, fl.GetBytes("missing"))
	})

	t.Run("Get", func(t *testing.T) {
		assert.Equal(t, "solo", fl.Get("b.txt"))
	})

	t.Run("Glob match", func(t *testing.T) {
		g := fl.Glob("dir/*")
		assert.Contains(t, g, "dir/a.txt")
		assert.NotContains(t, g, "b.txt")
	})

	t.Run("Glob invalid pattern falls back", func(t *testing.T) {
		g := fl.Glob("[")
		assert.Len(t, g, 2)
	})

	t.Run("AsConfig nil", func(t *testing.T) {
		var nf Files
		assert.Nil(t, nf.AsConfig())
	})

	t.Run("AsConfig", func(t *testing.T) {
		m := fl.AsConfig()
		assert.Equal(t, "solo", m["b.txt"])
		assert.Equal(t, "line1\nline2", m["a.txt"])
	})

	t.Run("AsSecrets nil", func(t *testing.T) {
		var nf Files
		assert.Nil(t, nf.AsSecrets())
	})

	t.Run("AsSecrets", func(t *testing.T) {
		m := fl.AsSecrets()
		assert.Equal(t, base64.StdEncoding.EncodeToString([]byte("solo")), m["b.txt"])
	})

	t.Run("Lines nil", func(t *testing.T) {
		var nf Files
		assert.Equal(t, []string{}, nf.Lines("a"))
	})

	t.Run("Lines missing", func(t *testing.T) {
		assert.Equal(t, []string{}, fl.Lines("missing"))
	})

	t.Run("Lines", func(t *testing.T) {
		assert.Equal(t, []string{"line1", "line2"}, fl.Lines("dir/a.txt"))
	})
}

func Test_Render(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		out, err := Render("Hello {{ .Name }}", map[string]any{"Name": "World"})
		assert.NoError(t, err)
		assert.Equal(t, "Hello World", out)
	})

	t.Run("invalid template", func(t *testing.T) {
		_, err := Render("{{ .Name", nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to compile attribute template")
	})

	t.Run("missing key errors", func(t *testing.T) {
		_, err := Render("{{ .Missing }}", map[string]any{})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to merge data with template")
	})
}

func Test_FuncMap_Closures(t *testing.T) {
	fm := FuncMap(nil)

	t.Run("b64url round trip", func(t *testing.T) {
		enc := fm["b64urlenc"].(func(string) string)
		dec := fm["b64urldec"].(func(string) (string, error))
		out, err := dec(enc("hello"))
		assert.NoError(t, err)
		assert.Equal(t, "hello", out)
	})

	t.Run("b64urldec invalid", func(t *testing.T) {
		dec := fm["b64urldec"].(func(string) (string, error))
		_, err := dec("!!!")
		assert.Error(t, err)
	})

	t.Run("jsonEscape round trip", func(t *testing.T) {
		enc := fm["jsonEscape"].(func(string) (string, error))
		dec := fm["jsonUnescape"].(func(string) (string, error))
		escaped, err := enc("he\"llo")
		assert.NoError(t, err)
		out, err := dec(`"` + escaped + `"`)
		assert.NoError(t, err)
		assert.Equal(t, "he\"llo", out)
	})

	t.Run("jsonUnescape invalid", func(t *testing.T) {
		dec := fm["jsonUnescape"].(func(string) (string, error))
		_, err := dec("not json")
		assert.Error(t, err)
	})

	t.Run("isodate time", func(t *testing.T) {
		isodate := fm["isodate"].(func(any) string)
		ts := time.Date(2023, 6, 2, 9, 10, 16, 0, time.UTC)
		assert.Equal(t, "2023-06-02T09:10:16Z", isodate(ts))
	})

	t.Run("isodate int64", func(t *testing.T) {
		isodate := fm["isodate"].(func(any) string)
		assert.NotEmpty(t, isodate(int64(0)))
	})

	t.Run("isodate default", func(t *testing.T) {
		isodate := fm["isodate"].(func(any) string)
		assert.NotEmpty(t, isodate("unsupported"))
	})

	t.Run("func map has sprig and extras", func(t *testing.T) {
		assert.Contains(t, fm, "toYaml")
		assert.Contains(t, fm, "secret")
		assert.Contains(t, fm, "upper") // sprig
	})
}
