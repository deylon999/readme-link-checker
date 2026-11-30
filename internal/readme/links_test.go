package readme

import (
	"slices"
	"testing"
)

func TestExtractURLsKeepsUniqueLinksInOrder(t *testing.T) {
	const markdown = "Первая ссылка: https://example.com/z\n" +
		"[Вторая ссылка](https://example.com/a)\n" +
		"[Повтор первой ссылки](https://example.com/z)\n" +
		"[Ссылка по HTTP](http://example.org/guide)\n" +
		"Повтор второй ссылки: https://example.com/a\n" +
		"[Инструкция](./docs/setup.md)"

	want := []string{
		"https://example.com/z",
		"https://example.com/a",
		"http://example.org/guide",
	}

	got := ExtractURLs([]byte(markdown))
	if !slices.Equal(got, want) {
		t.Errorf("получили %q, ожидали %q", got, want)
	}
}

func TestExtractURLsSkipsNonWebLinks(t *testing.T) {
	const markdown = "# Установка\n\n" +
		"[Инструкция](./docs/setup.md)\n" +
		"[Раздел](#установка)\n" +
		"[Почта](mailto:help@example.com)\n" +
		"[FTP](ftp://example.com/archive)\n" +
		"[Адрес без протокола](//example.com/docs)\n" +
		"[Адрес без имени сайта](https:///docs)"

	got := ExtractURLs([]byte(markdown))
	if len(got) != 0 {
		t.Errorf("получили %q, ожидали пустой список", got)
	}
}

func TestExtractURLsEmptyInput(t *testing.T) {
	got := ExtractURLs([]byte(""))
	if len(got) != 0 {
		t.Errorf("получили %q, ожидали пустой список", got)
	}
}
