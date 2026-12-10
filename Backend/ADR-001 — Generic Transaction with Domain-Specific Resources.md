# ADR-001 — Generic Transaction with Domain-Specific Resources

**Status:** Accepted
**Date:** 2026-12-07
**Decision Owners:** ESSP Project

## 1. Context

ESSP membutuhkan model data yang konsisten untuk berbagai modul, termasuk Payment, Shipping, Tax, Customs, dan Food Compliance.

Setiap modul memiliki karakteristik resource dan lifecycle yang berbeda. Menggunakan satu tabel transaksi untuk seluruh resource berisiko mencampurkan konsep yang sebenarnya tidak memiliki lifecycle transaksi.

Sebaliknya, membuat seluruh modul sepenuhnya independen dapat menyebabkan duplikasi metadata dan mekanisme umum.

## 2. Decision Drivers

- Konsistensi identitas dan metadata transaksi.
- Pemisahan tanggung jawab antar-domain.
- Dukungan lifecycle dan event history.
- Referential integrity.
- Kemudahan menambahkan modul baru.
- Tidak memaksakan resource non-transaksional menjadi transaksi.

## 3. Considered Options

### Option A — One Generic Transaction Table

Semua resource dari seluruh modul disimpan dalam satu tabel transaksi.

**Kelebihan:**

- Model data terlihat sederhana.
- Query lintas modul lebih mudah pada level umum.

**Kekurangan:**

- Banyak kolom menjadi tidak relevan untuk modul tertentu.
- Resource dengan lifecycle berbeda dipaksakan ke satu abstraksi.
- Domain-specific data sulit dimodelkan secara bersih.

### Option B — Fully Independent Module Tables

Setiap modul memiliki model transaksi dan lifecycle sendiri tanpa tabel transaksi bersama.

**Kelebihan:**

- Setiap domain memiliki kebebasan penuh.
- Model khusus domain lebih mudah dikembangkan.

**Kekurangan:**

- Metadata umum berpotensi terduplikasi.
- Query dan operasi lintas modul lebih kompleks.
- Mekanisme umum seperti audit dan idempotency membutuhkan integrasi tambahan.

### Option C — Generic Transaction with Domain-Specific Tables

Menggunakan tabel `transactions` untuk resource yang memiliki lifecycle transaksi, lalu menyimpan detail domain pada tabel khusus.

Resource yang tidak membutuhkan transaction lifecycle memiliki model resource tersendiri.

## 4. Decision

**Option C is accepted.**

ESSP akan menggunakan:

- `transactions` untuk identitas, tenant, environment, provider, dan status umum transaksi.
- Tabel domain seperti `payment_transactions` dan `shipping_shipments` untuk detail khusus.
- Model resource tersendiri untuk quote, tax calculation, customs assessment, dan compliance validation apabila tidak membutuhkan transaction lifecycle.

## 5. Rationale

Pendekatan ini mempertahankan konsistensi platform tanpa menghilangkan batas domain.

Tidak semua operasi eksternal merupakan transaksi. Model data harus mengikuti karakteristik resource dan lifecycle-nya, bukan memaksakan semua operasi ke satu tabel.

## 6. Consequences

### Positive

- Metadata transaksi umum memiliki satu model.
- Domain-specific data tetap terpisah.
- Modul baru dapat menggunakan abstraksi bersama bila sesuai.
- Resource non-transaksional tidak dipaksakan ke transaction model.

### Negative

- Relasi antara tabel umum dan tabel domain perlu dijaga.
- Query tertentu membutuhkan join.
- Setiap modul tetap perlu mendefinisikan lifecycle dan detail datanya.

### Risks

- Abstraksi transaksi dapat menjadi terlalu luas jika batas domain tidak dijaga.
- Perbedaan lifecycle antar-modul dapat menimbulkan status yang tidak konsisten.

## 7. Impacted Documents

- `00-PROJECT-CONTEXT.md`
- `01-SYSTEM-ARCHITECTURE.md`
- `02-DATABASE-DESIGN.md`
- Future: `03-API-SPECIFICATION.md`

## 8. Implementation Status

- [x] Decision approved.
- [x] Database design updated.
- [ ] Implementation completed.
- [ ] Implementation verified.

## 9. References

- ESSP Database Design, Section 5.4.
- ESSP System Architecture.
