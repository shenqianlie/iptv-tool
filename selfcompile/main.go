package main

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

//go:embed main.go
var selfSource []byte

func digits(b []byte) string {
	sum := sha256.Sum256(b)
	return fmt.Sprintf("%x", sum[:8])
}

func main() {
	// 作为子进程被调用时：原样输出自身源码，供父进程校验。
	if len(os.Args) > 1 && os.Args[1] == "--dump" {
		os.Stdout.Write(selfSource)
		return
	}

	fmt.Printf("自编译程序启动，自身源码 %d 字节，指纹 %s\n", len(selfSource), digits(selfSource))

	dir, err := os.MkdirTemp("", "selfcompile-*")
	if err != nil {
		fail(err)
	}
	defer os.RemoveAll(dir)

	// 1. 从嵌入的数据还原出源码。
	src := filepath.Join(dir, "main.go")
	if err := os.WriteFile(src, selfSource, 0o644); err != nil {
		fail(err)
	}
	fmt.Println("1. 已从二进制中还原源码 ->", src)

	// 2. 调用 Go 工具链重新编译。
	out := filepath.Join(dir, "rebuilt")
	cmd := exec.Command("go", "build", "-o", out, src)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		fail(fmt.Errorf("重新编译失败: %w", err))
	}
	fmt.Println("2. 重新编译完成 ->", out)

	// 3. 运行新产物，让它吐出自己内嵌的源码，与原始源码逐字节比对。
	dump, err := exec.Command(out, "--dump").Output()
	if err != nil {
		fail(fmt.Errorf("运行新产物失败: %w", err))
	}
	fmt.Printf("3. 新产物内嵌源码 %d 字节，指纹 %s\n", len(dump), digits(dump))

	if bytes.Equal(dump, selfSource) {
		fmt.Println("✓ 校验通过：重新编译出的程序与自身源码完全一致（自编译成功）")
		return
	}
	fail(fmt.Errorf("校验失败：重新编译出的源码与自身不一致"))
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "✗", err)
	os.Exit(1)
}
