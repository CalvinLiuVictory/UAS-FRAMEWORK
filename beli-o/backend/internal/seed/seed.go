// Package seed mengisi data demo yang realistis (C4). Hanya untuk pengembangan dan demo.
package seed

import (
	"fmt"

	"belio/internal/concepts/authentication"
	"belio/internal/concepts/product"
	"belio/internal/syncs"
)

// Demo membuat komunitas, titik temu, kategori, akun (admin, 2 penjual, 2 pembeli), dan produk.
// Semua akun demo memakai kata sandi password.
func Demo(app *syncs.App, password string) error {
	c := app.C
	comm, err := c.Community.Create("Universitas Contoh", "Surabaya")
	if err != nil {
		return err
	}
	if err := c.Community.AddDomain(comm, "kampus.ac.id"); err != nil {
		return err
	}
	for _, p := range [][2]string{{"Gerbang Utama", "Dekat pos satpam"}, {"Kantin Pusat", "Depan kasir kantin"}, {"Perpustakaan", "Lobi lantai 1"}} {
		if _, err := c.Order.AddHandoverPoint(p[0], p[1], comm); err != nil {
			return err
		}
	}
	// Migrasi bisa sudah memasukkan kategori; tambah hanya yang belum ada (nama harus unik).
	cats := map[string]string{}
	for _, k := range c.Product.ListCategories() {
		cats[k.Name] = k.ID
	}
	for _, n := range []string{"Elektronik", "Buku & Alat Tulis", "Fesyen", "Perlengkapan Kos", "Makanan & Minuman", "Kecantikan & Kesehatan", "Hobi & Olahraga", "Jasa", "Lainnya"} {
		if cats[n] == "" {
			cats[n] = c.Product.AddCategory(n)
		}
	}
	c.Auth.CreateAdmin("Admin Beli-O", "admin@belio.test", password)
	signup := func(name, email string, role authentication.Role) (string, error) {
		reg, err := app.Register(name, email, password, role)
		if err != nil {
			return "", err
		}
		return reg.User, app.VerifyEmail(reg.VerificationToken)
	}
	sari, err := signup("Sari Dewi", "sari@kampus.ac.id", authentication.Seller)
	if err != nil {
		return err
	}
	rudi, err := signup("Rudi Hartono", "rudi@kampus.ac.id", authentication.Seller)
	if err != nil {
		return err
	}
	for _, b := range [][2]string{{"Bima Pratama", "bima@kampus.ac.id"}, {"Citra Lestari", "citra@kampus.ac.id"}} {
		if _, err := signup(b[0], b[1], authentication.Buyer); err != nil {
			return err
		}
	}
	items := []struct {
		seller string
		in     product.Input
	}{
		{sari, product.Input{Title: "Kalkulus Edisi 9", Description: "Buku kuliah, kondisi bagus, sedikit coretan.", PriceIDR: 85000, Stock: 3, CategoryIDs: []string{cats["Buku & Alat Tulis"]}}},
		{sari, product.Input{Title: "Kalkulator Ilmiah", Description: "Casio fx-991, baterai baru.", PriceIDR: 120000, Stock: 2, CategoryIDs: []string{cats["Elektronik"]}}},
		{sari, product.Input{Title: "Lampu Belajar LED", Description: "Bisa diatur terang, kabel 1,5 m.", PriceIDR: 45000, Stock: 5, CategoryIDs: []string{cats["Elektronik"], cats["Perlengkapan Kos"]}}},
		{rudi, product.Input{Title: "Jaket Almamater L", Description: "Dipakai satu semester.", PriceIDR: 95000, Stock: 1, CategoryIDs: []string{cats["Fesyen"]}}},
		{rudi, product.Input{Title: "Rak Buku Lipat", Description: "Kayu ringan, muat di kamar kos.", PriceIDR: 70000, Stock: 2, CategoryIDs: []string{cats["Perlengkapan Kos"]}}},
		{rudi, product.Input{Title: "Fisika Dasar Jilid 1", Description: "Lengkap dengan kunci soal.", PriceIDR: 60000, Stock: 4, CategoryIDs: []string{cats["Buku & Alat Tulis"]}}},
	}
	for _, it := range items {
		if _, err := c.Product.Create(it.seller, it.in); err != nil {
			return fmt.Errorf("produk %q: %w", it.in.Title, err)
		}
	}
	return nil
}
