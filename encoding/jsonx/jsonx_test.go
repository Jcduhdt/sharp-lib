package jsonx_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Jcduhdt/sharp-lib/encoding/jsonx"
)

type sample struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func TestUnmarshal(t *testing.T) {
	got, err := jsonx.Unmarshal[sample]([]byte(`{"name":"astrolabe","age":1}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Name != "astrolabe" || got.Age != 1 {
		t.Fatalf("got %+v, want {Name:astrolabe Age:1}", got)
	}

	if _, err := jsonx.Unmarshal[sample]([]byte(`{invalid`)); err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}

func TestUnmarshalString(t *testing.T) {
	got, err := jsonx.UnmarshalString[sample](`{"name":"sharp","age":2}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Name != "sharp" || got.Age != 2 {
		t.Fatalf("got %+v", got)
	}

	if _, err := jsonx.UnmarshalString[sample](`{"name":123}`); err == nil {
		t.Fatal("expected type mismatch error, got nil")
	}
}

func TestUnmarshalStrict(t *testing.T) {
	got, err := jsonx.UnmarshalStrict[sample]([]byte(`{"name":"ok","age":3}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Name != "ok" || got.Age != 3 {
		t.Fatalf("got %+v", got)
	}

	if _, err := jsonx.UnmarshalStrict[sample]([]byte(`{"name":"ok","age":3,"extra":true}`)); err == nil {
		t.Fatal("expected error for unknown field, got nil")
	}
	if _, err := jsonx.UnmarshalStrict[sample]([]byte(`{"name":"ok","age":3} trailing`)); err == nil {
		t.Fatal("expected error for trailing garbage, got nil")
	}
}

func TestMarshalAndStringNoHTMLEscape(t *testing.T) {
	in := map[string]string{"url": "https://a.com?x=1&y=2", "tag": "<b>hi</b>"}
	b, err := jsonx.Marshal(in)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}
	if strings.Contains(string(b), `\u003c`) || strings.Contains(string(b), `\u0026`) {
		t.Fatalf("expected no HTML escaping, got %s", b)
	}

	s, err := jsonx.MarshalString(in)
	if err != nil {
		t.Fatalf("MarshalString error: %v", err)
	}
	if s != string(b) {
		t.Fatalf("MarshalString %q != Marshal %q", s, b)
	}
}

func TestPretty(t *testing.T) {
	got := jsonx.Pretty(sample{Name: "a&b", Age: 1})
	want := "{\n  \"name\": \"a&b\",\n  \"age\": 1\n}"
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}

	errOut := jsonx.Pretty(make(chan int))
	if !strings.HasPrefix(errOut, "<jsonx.Pretty error:") {
		t.Fatalf("expected error string, got %q", errOut)
	}
}

func TestReadWriteFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cfg.json")
	in := sample{Name: "file", Age: 42}

	if err := jsonx.WriteFile(path, in, 0o600); err != nil {
		t.Fatalf("WriteFile error: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat error: %v", err)
	}
	if gotPerm := info.Mode().Perm(); gotPerm != 0o600 {
		t.Fatalf("perm got %o, want 600", gotPerm)
	}

	got, err := jsonx.ReadFile[sample](path)
	if err != nil {
		t.Fatalf("ReadFile error: %v", err)
	}
	if got != in {
		t.Fatalf("got %+v, want %+v", got, in)
	}

	// 不存在的文件
	if _, err := jsonx.ReadFile[sample](filepath.Join(dir, "missing.json")); err == nil {
		t.Fatal("expected error for missing file")
	}
	// 不可序列化的值
	if err := jsonx.WriteFile(path, make(chan int), 0o600); err == nil {
		t.Fatal("expected error for unmarshalable value")
	}
	// 目标目录不存在
	if err := jsonx.WriteFile(filepath.Join(dir, "nope", "cfg.json"), in, 0o600); err == nil {
		t.Fatal("expected error for missing parent dir")
	}
}

func TestAliases(t *testing.T) {
	raw := jsonx.RawMessage(`{"n":123}`)
	m, err := jsonx.Unmarshal[map[string]jsonx.Number](raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m["n"].String() != "123" {
		t.Fatalf("got %q, want 123", m["n"])
	}
}

func ExampleUnmarshal() {
	s, err := jsonx.Unmarshal[sample]([]byte(`{"name":"go","age":10}`))
	fmt.Println(err, s.Name, s.Age)
	// Output: <nil> go 10
}

func ExampleUnmarshalString() {
	s, err := jsonx.UnmarshalString[sample](`{"name":"go","age":10}`)
	fmt.Println(err, s.Name, s.Age)
	// Output: <nil> go 10
}

func ExampleUnmarshalStrict() {
	_, err := jsonx.UnmarshalStrict[sample]([]byte(`{"name":"go","age":10,"unknown":1}`))
	fmt.Println(err != nil)
	// Output: true
}

func ExampleMarshal() {
	b, err := jsonx.Marshal(map[string]string{"q": "a&b"})
	fmt.Println(err, string(b))
	// Output: <nil> {"q":"a&b"}
}

func ExampleMarshalString() {
	s, err := jsonx.MarshalString(map[string]string{"q": "a<b"})
	fmt.Println(err, s)
	// Output: <nil> {"q":"a<b"}
}

func ExamplePretty() {
	fmt.Println(jsonx.Pretty(sample{Name: "go", Age: 10}))
	// Output:
	// {
	//   "name": "go",
	//   "age": 10
	// }
}

func ExampleWriteFile() {
	dir, _ := os.MkdirTemp("", "jsonx-ex-*")
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "data.json")
	_ = jsonx.WriteFile(path, sample{Name: "go", Age: 10}, 0o600)
	got, _ := jsonx.ReadFile[sample](path)
	fmt.Println(got.Name, got.Age)
	// Output: go 10
}

func ExampleReadFile() {
	dir, _ := os.MkdirTemp("", "jsonx-ex-*")
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "data.json")
	_ = os.WriteFile(path, []byte(`{"name":"go","age":10}`), 0o600)
	got, _ := jsonx.ReadFile[sample](path)
	fmt.Println(got.Name, got.Age)
	// Output: go 10
}
