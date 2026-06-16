//go:build ignore

package main

import (
	"crypto/aes"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Uso: go run inspect.go <arquivo.pdf>")
		os.Exit(1)
	}

	path := os.Args[1]
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao ler arquivo: %v\n", err)
		os.Exit(1)
	}

	size := len(data)
	block := aes.BlockSize // 16

	fmt.Println(strings.Repeat("─", 60))
	fmt.Printf("  Arquivo  : %s\n", path)
	fmt.Printf("  Tamanho  : %d bytes\n", size)
	fmt.Println(strings.Repeat("─", 60))

	// ── Assinatura do arquivo ─────────────────────────────────
	fmt.Println("\n[1] ASSINATURA (primeiros 16 bytes — raw hex)")
	fmt.Printf("    %s\n", hex.EncodeToString(data[:min(16, size)]))
	fmt.Printf("    ASCII: %q\n", printable(data[:min(16, size)]))

	knownSigs := map[string]string{
		"255044462d":       "PDF nativo (%PDF-)",
		"504b0304":         "ZIP / Office Open XML",
		"d0cf11e0a1b11ae1": "OLE2 (Office legado)",
		"7b5c727466":       "RTF",
		"89504e47":         "PNG",
		"ffd8ff":           "JPEG",
	}
	hexPrefix := hex.EncodeToString(data[:min(8, size)])
	detected := "desconhecido / binário arbitrário (possível ciphertext)"
	for sig, label := range knownSigs {
		if strings.HasPrefix(hexPrefix, sig) {
			detected = label
			break
		}
	}
	fmt.Printf("    Formato detectado: %s\n", detected)

	// ── Análise de alinhamento AES-CBC ────────────────────────
	fmt.Println("\n[2] ALINHAMENTO AES-CBC (block size = 16)")
	fmt.Printf("    size %% 16 = %d", size%block)
	if size%block == 0 {
		fmt.Println("  ✓ alinhado")
	} else {
		fmt.Printf("  ✗ NÃO alinhado — faltam %d bytes para o próximo múltiplo\n", block-size%block)
	}

	// ── Hipótese: layout [IV(16)][ciphertext] ─────────────────
	fmt.Println("\n[3] HIPÓTESE: layout [IV (16 bytes)] + [ciphertext]")
	rest := size - block
	fmt.Printf("    IV candidato  : %s\n", hex.EncodeToString(data[:block]))
	fmt.Printf("    Ciphertext    : %d bytes", rest)
	if rest > 0 && rest%block == 0 {
		fmt.Println("  ✓ alinhado")
	} else {
		fmt.Println("  ✗ NÃO alinhado")
	}

	// ── Hipótese: layout [ciphertext][IV(16)] ─────────────────
	fmt.Println("\n[4] HIPÓTESE: layout [ciphertext] + [IV (16 bytes) no final]")
	rest2 := size - block
	fmt.Printf("    IV candidato  : %s\n", hex.EncodeToString(data[max(0, size-block):]))
	fmt.Printf("    Ciphertext    : %d bytes", rest2)
	if rest2 > 0 && rest2%block == 0 {
		fmt.Println("  ✓ alinhado")
	} else {
		fmt.Println("  ✗ NÃO alinhado")
	}

	// ── Hipótese: sem IV (ciphertext puro) ───────────────────
	fmt.Println("\n[5] HIPÓTESE: sem IV (ciphertext puro, IV embutido na senha)")
	fmt.Printf("    Ciphertext    : %d bytes", size)
	if size%block == 0 {
		fmt.Println("  ✓ alinhado")
	} else {
		fmt.Println("  ✗ NÃO alinhado")
	}

	// ── Últimos 16 bytes ─────────────────────────────────────
	fmt.Println("\n[6] ÚLTIMOS 16 bytes (raw hex)")
	fmt.Printf("    %s\n", hex.EncodeToString(data[max(0, size-16):]))

	// ── Entropia aproximada ───────────────────────────────────
	fmt.Println("\n[7] ENTROPIA (frequência de bytes — amostra 256 bytes do meio)")
	start := size/2 - 128
	if start < 0 {
		start = 0
	}
	sample := data[start:min(start+256, size)]
	freq := [256]int{}
	for _, b := range sample {
		freq[b]++
	}
	unique := 0
	for _, c := range freq {
		if c > 0 {
			unique++
		}
	}
	fmt.Printf("    Bytes únicos na amostra: %d/256", unique)
	if unique > 200 {
		fmt.Println("  → alta entropia (parece ciphertext ou comprimido)")
	} else if unique > 100 {
		fmt.Println("  → entropia média")
	} else {
		fmt.Println("  → baixa entropia (pode ser texto/PDF plaintext)")
	}

	fmt.Println("\n" + strings.Repeat("─", 60))
	fmt.Println("  Cole a saída acima para diagnóstico.")
	fmt.Println(strings.Repeat("─", 60))
}

func printable(b []byte) string {
	out := make([]byte, len(b))
	for i, c := range b {
		if c >= 32 && c < 127 {
			out[i] = c
		} else {
			out[i] = '.'
		}
	}
	return string(out)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
