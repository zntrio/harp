// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package log

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func bufferLogger() (*zap.Logger, *bytes.Buffer) {
	buf := &bytes.Buffer{}
	enc := zapcore.NewJSONEncoder(zapcore.EncoderConfig{
		MessageKey: "msg",
		LevelKey:   "level",
	})
	core := zapcore.NewCore(enc, zapcore.AddSync(buf), zapcore.DebugLevel)
	return zap.New(core), buf
}

type nopCloser struct{}

func (nopCloser) Close() error { return nil }

type errCloser struct {
	err error
}

func (c errCloser) Close() error { return c.err }

func Test_NewFactory(t *testing.T) {
	zl, buf := bufferLogger()
	f := NewFactory(zl)

	if f.Name() != "zap" {
		t.Fatalf("unexpected factory name: %s", f.Name())
	}

	f.Bg().Info("hello", zap.String("k", "v"))
	out := buf.String()
	if !strings.Contains(out, "hello") || !strings.Contains(out, `"k":"v"`) {
		t.Fatalf("unexpected log output: %s", out)
	}

	f.For(context.Background()).Debug("ctx-msg")
	if !strings.Contains(buf.String(), "ctx-msg") {
		t.Fatalf("context logger did not write: %s", buf.String())
	}

	child := f.With(zap.String("a", "b"))
	if child.Name() != "zap" {
		t.Fatalf("unexpected child factory name: %s", child.Name())
	}
	child.Bg().Warn("warn-msg")
	out = buf.String()
	if !strings.Contains(out, "warn-msg") || !strings.Contains(out, `"a":"b"`) {
		t.Fatalf("unexpected child log output: %s", out)
	}
}

func Test_SetLoggerFactory(t *testing.T) {
	orig := defaultFactory
	t.Cleanup(func() { SetLoggerFactory(orig) })

	zl, buf := bufferLogger()
	f := NewFactory(zl)

	// First registration (nil factory branch).
	defaultFactory = nil
	SetLoggerFactory(f)
	if Default() != f {
		t.Fatal("expected default factory to be replaced")
	}

	// Second registration (replacement branch).
	SetLoggerFactory(f)

	Bg().Info("bg-msg")
	For(context.Background()).Info("for-msg")
	out := buf.String()
	if !strings.Contains(out, "bg-msg") || !strings.Contains(out, "for-msg") {
		t.Fatalf("unexpected log output: %s", out)
	}
}

func Test_checkFactory_Panic(t *testing.T) {
	orig := defaultFactory
	t.Cleanup(func() { SetLoggerFactory(orig) })

	defaultFactory = nil
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic with nil factory")
		}
	}()
	Default()
}

func Test_CheckErr(t *testing.T) {
	orig := defaultFactory
	t.Cleanup(func() { SetLoggerFactory(orig) })

	zl, buf := bufferLogger()
	SetLoggerFactory(NewFactory(zl))

	CheckErr("plain", nil)
	if buf.Len() != 0 {
		t.Fatalf("expected no output with nil error, got %s", buf.String())
	}

	CheckErr("with-err", errors.New("boom"))
	CheckErrCtx(context.Background(), "with-err-ctx", errors.New("boom2"))
	out := buf.String()
	for _, want := range []string{"with-err", "boom", "with-err-ctx", "boom2"} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q in output: %s", want, out)
		}
	}
}

func Test_SafeClose(t *testing.T) {
	orig := defaultFactory
	t.Cleanup(func() { SetLoggerFactory(orig) })

	zl, buf := bufferLogger()
	SetLoggerFactory(NewFactory(zl))

	SafeClose(nopCloser{}, "close-ok")
	if buf.Len() != 0 {
		t.Fatalf("expected no output with nil close error, got %s", buf.String())
	}

	SafeClose(errCloser{errors.New("close-boom")}, "close-err")
	SafeCloseCtx(context.Background(), errCloser{errors.New("close-boom-ctx")}, "close-err-ctx")
	out := buf.String()
	for _, want := range []string{"close-err", "close-boom", "close-err-ctx", "close-boom-ctx"} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q in output: %s", want, out)
		}
	}
}

func Test_Setup(t *testing.T) {
	orig := defaultFactory
	t.Cleanup(func() { SetLoggerFactory(orig) })

	Setup(context.Background(), &Options{
		Debug:    false,
		LogLevel: "info",
		AppName:  "test-app",
		AppID:    "test-id",
		Version:  "1.2.3",
		Revision: "abc",
	})
	if Default().Name() != "zap" {
		t.Fatalf("unexpected factory after Setup: %s", Default().Name())
	}

	// Debug mode forces debug level and development config.
	Setup(context.Background(), &Options{
		Debug:    true,
		LogLevel: "info",
		AppName:  "test-app",
	})

	// Invalid log level panics.
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic with invalid log level")
		}
	}()
	Setup(context.Background(), &Options{LogLevel: "bogus"})
}
