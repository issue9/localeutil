// SPDX-FileCopyrightText: 2020-2026 caixw
//
// SPDX-License-Identifier: MIT

package localeutil

import (
	"errors"
	"fmt"
	"testing"

	"github.com/issue9/assert/v6"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

var (
	_ Stringer = phrase{}
	_ Stringer = &phrase{}
	_ Stringer = StringPhrase("123")

	_ error    = &phraseError{}
	_ Stringer = &phraseError{}

	_ error    = &stringError{}
	_ Stringer = &stringError{}
)

func TestStringer(t *testing.T) {
	a := assert.New(t, false)

	a.NotError(message.SetString(language.SimplifiedChinese, "k1", "cn")).
		NotError(message.SetString(language.TraditionalChinese, "k1", "tw")).
		NotError(message.SetString(language.SimplifiedChinese, "k2 %s", "cn %[1]s")).
		NotError(message.SetString(language.TraditionalChinese, "k2 %s", "tw %[1]s"))
	cnp := message.NewPrinter(language.SimplifiedChinese, message.Catalog(message.DefaultCatalog))
	twp := message.NewPrinter(language.TraditionalChinese, message.Catalog(message.DefaultCatalog))

	// 转换为 StringPhrase
	k1 := Phrase("k1")
	a.Equal(k1.LocaleString(cnp), "cn").
		Equal(k1.LocaleString(twp), "tw").
		Equal(k1.LocaleString(nil), "k1")

	// phrase
	k2 := Phrase("k2 %s", k1)
	a.Equal(k2.LocaleString(cnp), "cn cn").
		Equal(k2.LocaleString(twp), "tw tw").
		Equal(k2.LocaleString(nil), "k2 k1")

	// 嵌套
	k3 := Phrase("k2 %s", k2)
	a.Equal(k3.LocaleString(cnp), "cn cn cn").
		Equal(k3.LocaleString(twp), "tw tw tw").
		Equal(k3.LocaleString(nil), "k2 k2 k1")

	kn := Phrase("not-exists")
	a.Equal(kn.LocaleString(twp), "not-exists").
		Equal(kn.LocaleString(nil), "not-exists")
}

func TestError(t *testing.T) {
	a := assert.New(t, false)

	a.NotError(message.SetString(language.SimplifiedChinese, "k1", "cn")).
		NotError(message.SetString(language.TraditionalChinese, "k1", "tw")).
		NotError(message.SetString(language.SimplifiedChinese, "k2 %s", "cn %[1]s")).
		NotError(message.SetString(language.TraditionalChinese, "k2 %s", "tw %[1]s"))
	cnp := message.NewPrinter(language.SimplifiedChinese, message.Catalog(message.DefaultCatalog))
	twp := message.NewPrinter(language.TraditionalChinese, message.Catalog(message.DefaultCatalog))

	err := Error("k1")
	le, ok := err.(Stringer)
	a.True(ok).NotNil(le).
		Equal(le.LocaleString(cnp), "cn").
		Equal(le.LocaleString(twp), "tw").
		Equal(err.Error(), "k1")

	err = Error("k2 %s", err)
	le, ok = err.(Stringer)
	a.True(ok).NotNil(le).
		Equal(le.LocaleString(cnp), "cn cn").
		Equal(le.LocaleString(twp), "tw tw").
		Equal(err.Error(), "k2 k1")

	err = Error("not-exists")
	le, ok = err.(Stringer)
	a.True(ok).NotNil(le).
		Equal(le.LocaleString(twp), "not-exists")

	// errors.Is

	err1 := Error("k1")
	a.Equal(Error("k1"), err1).
		ErrorIs(err1, err1).
		ErrorIs(fmt.Errorf("err2 %w", err1), err1).
		ErrorIs(Error("is %s", err1), err1).
		ErrorIs(Error("is %s %s", errors.New("abc"), err1), err1).
		False(errors.Is(Error("k1"), Error("k1"))).             // 非同一个对象，行为与 errors.New 是相同的
		False(errors.Is(Error("k2 %d", 1), Error("k2 %d", 1))). // 参数相同的非同一对象
		False(errors.Is(Error("k2 %d", 1), Error("k2 %d", 2))).
		False(errors.Is(Error("k1"), errors.New("k1")))
}
