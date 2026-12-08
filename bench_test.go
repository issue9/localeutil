// SPDX-FileCopyrightText: 2020-2026 caixw
//
// SPDX-License-Identifier: MIT

package localeutil

import (
	"testing"

	"github.com/issue9/assert/v6"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

func BenchmarkPhrase_LocaleString(b *testing.B) {
	a := assert.New(b, false)

	a.NotError(message.SetString(language.SimplifiedChinese, "k1", "cn")).
		NotError(message.SetString(language.SimplifiedChinese, "k2 %[1]s", "cn %[1]s")).
		NotError(message.SetString(language.SimplifiedChinese, "k3 %[1]s", "cn %[1]s")).
		NotError(message.SetString(language.SimplifiedChinese, "k4 %[1]s %[2]s %[3]s", "cn %[1]s %[2]s %[3]s"))
	cnp := message.NewPrinter(language.SimplifiedChinese, message.Catalog(message.DefaultCatalog))

	p1 := Phrase("k1")
	b.Run("0 Stringer", func(b *testing.B) {
		b.ReportAllocs()
		var result string
		for b.Loop() {
			result = p1.LocaleString(cnp)
		}
		a.Equal(result, "cn")
	})
	b.Run("0 Stringer p=nil", func(b *testing.B) {
		b.ReportAllocs()
		var result string
		for b.Loop() {
			result = p1.LocaleString(nil)
		}
		a.Equal(result, "k1")
	})

	p2 := Phrase("k2 %[1]s", p1)
	b.Run("1 Stringer", func(b *testing.B) {
		b.ReportAllocs()
		var result string
		for b.Loop() {
			result = p2.LocaleString(cnp)
		}
		a.Equal(result, "cn cn")
	})
	b.Run("1 Stringer p=nil", func(b *testing.B) {
		b.ReportAllocs()
		var result string
		for b.Loop() {
			result = p2.LocaleString(nil)
		}
		a.Equal(result, "k2 k1")
	})

	p3 := Phrase("k3 %[1]s", p2)
	b.Run("2 Stringer", func(b *testing.B) {
		b.ReportAllocs()
		var result string
		for b.Loop() {
			result = p3.LocaleString(cnp)
		}
		a.Equal(result, "cn cn cn")
	})
	b.Run("2 Stringer p=nil", func(b *testing.B) {
		b.ReportAllocs()
		var result string
		for b.Loop() {
			result = p3.LocaleString(nil)
		}
		a.Equal(result, "k3 k2 k1")
	})

	p4 := Phrase("k4 %[1]s %[2]s %[3]s", p1, p1, p1)
	b.Run("3 Stringer", func(b *testing.B) {
		b.ReportAllocs()
		var result string
		for b.Loop() {
			result = p4.LocaleString(cnp)
		}
		a.Equal(result, "cn cn cn cn")
	})
	b.Run("3 Stringer p=nil", func(b *testing.B) {
		b.ReportAllocs()
		var result string
		for b.Loop() {
			result = p4.LocaleString(nil)
		}
		a.Equal(result, "k4 k1 k1 k1")
	})
}

func BenchmarkPhrase_Append(b *testing.B) {
	a := assert.New(b, false)

	a.NotError(message.SetString(language.SimplifiedChinese, "bench-append-value", "cn")).
		NotError(message.SetString(language.SimplifiedChinese, "bench-append %s", "简体 %[1]s"))
	cnp := message.NewPrinter(language.SimplifiedChinese, message.Catalog(message.DefaultCatalog))
	p := Phrase("bench-append %s", Phrase("bench-append-value"))

	for _, tc := range []struct {
		name    string
		printer *Printer
		want    string
	}{
		{name: "localized", printer: cnp, want: "简体 cn"},
		{name: "nil-printer", want: "bench-append bench-append-value"},
	} {
		b.Run(tc.name+"/LocaleString", func(b *testing.B) {
			a := assert.New(b, false)
			var result string
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				result = p.LocaleString(tc.printer)
			}
			a.Equal(result, tc.want)
		})

		b.Run(tc.name+"/Appender.Append", func(b *testing.B) {
			a := assert.New(b, false)
			buf := make([]byte, 0, 64)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				buf = p.Append(buf[:0], tc.printer)
			}
			a.Equal(string(buf), tc.want)
		})

		b.Run(tc.name+"/Append", func(b *testing.B) {
			a := assert.New(b, false)
			buf := make([]byte, 0, 64)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				buf = Append(tc.printer, buf[:0], p)
			}
			a.Equal(string(buf), tc.want)
		})
	}
}
