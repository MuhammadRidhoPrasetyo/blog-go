# Go Backend Learning Journey 🚀

> **Learning by building, not by copying.**

Repository ini adalah dokumentasi perjalanan pribadi saya dalam mempelajari **Golang (Go)** untuk pengembangan backend, dimulai dari REST API sederhana hingga topik arsitektur dan sistem terdistribusi.

Project utama yang saya kembangkan adalah **Blog API** menggunakan **Gin** dan **GORM**, dengan fitur artikel, kategori, tag, autentikasi, dan workspace. Fitur serta arsitekturnya akan dikembangkan secara bertahap mengikuti roadmap di bawah.

> [!NOTE]
> Repository ini dibuat untuk **belajar dan bereksperimen**, bukan sebagai template siap produksi. Implementasi dan desainnya dapat berubah seiring bertambahnya pemahaman.

## 🎯 Tujuan

- Memahami fundamental Go dan idiom penulisan kode Go.
- Mempelajari pembangunan REST API, database, autentikasi, dan otorisasi.
- Berlatih refactoring serta memahami alasan penggunaan berbagai design pattern.
- Memahami testing, caching, asynchronous processing, deployment, dan software architecture.
- Mendokumentasikan proses belajar melalui commit, branch, dan Git tag.

## ✍️ Cara Saya Belajar

**Seluruh latihan kode saya kerjakan dengan mengetik secara manual, tanpa copy-paste dari materi tutorial.** Tujuannya bukan sekadar menghasilkan aplikasi yang berjalan, tetapi memahami fungsi setiap baris kode dan proses di baliknya.

Materi pembelajaran dan roadmap **disusun dengan bantuan AI (ChatGPT)** sebagai panduan belajar. AI membantu menyusun penjelasan, contoh implementasi, urutan materi, dan ide pengembangan. Saya kemudian mempelajari, mengetik ulang, menjalankan, menguji, dan memperbaiki kode melalui praktik langsung.

Prinsip yang saya terapkan:

1. Baca materi dan pahami konsepnya terlebih dahulu.
2. Ketik kode secara manual, **bukan copy-paste**.
3. Jalankan aplikasi dan amati hasilnya.
4. Cari penyebab error, lakukan debugging, dan pahami solusinya.
5. Uji endpoint dan perubahan perilaku aplikasi.
6. Refactor secara bertahap, lalu dokumentasikan lewat Git commit dan tag.

**AI adalah pendamping belajar, bukan pengganti proses memahami kode.** Contoh yang dihasilkan AI tetap perlu diverifikasi melalui dokumentasi resmi dan pengujian sendiri.

## 🛠️ Teknologi yang Dipelajari

| Area | Teknologi / Konsep |
| --- | --- |
| Bahasa | Go (Golang) |
| HTTP Framework | Gin |
| ORM | GORM |
| Database | PostgreSQL / MySQL |
| Authentication | JWT, bcrypt |
| Authorization | RBAC, permissions, multi-workspace |
| Storage | Local storage, S3-compatible object storage |
| Cache | Redis |
| Background Jobs | Goroutine, channel, Asynq, message broker |
| Testing | Go testing, `httptest`, integration testing |
| Observability | Structured logging, Prometheus, OpenTelemetry |
| Deployment | Docker, Docker Compose, GitHub Actions |
| Architecture | Service–Repository, Modular Monolith, Microservices |

> Tidak semua teknologi digunakan sejak awal. Masing-masing diperkenalkan secara bertahap sesuai kebutuhan pembelajaran.

## 🗺️ Roadmap Pembelajaran

Status di bawah ini adalah **daftar target belajar**, bukan klaim bahwa semua fitur sudah selesai diimplementasikan.

| Versi / Tahap | Materi | Target Pembelajaran |
| --- | --- | --- |
| `v1.0.0` | Simple CRUD REST API | Gin, GORM, model, handler, category, tag, article, register, login, logout |
| `v1.1.0` | Service–Repository Pattern | Memisahkan handler, business logic, repository, dependency injection sederhana, Git tag |
| `v2.0.0` | Workspace & RBAC | Multi-workspace, membership, roles, permissions, tenant isolation |
| `v2.1.0` | Advanced Workspace & Content | Custom role, invitation, transfer ownership, publishing workflow, revision, audit log |
| `v2.2.0` | Advanced Query & API | Pagination, filtering, searching, sorting, indexing, OpenAPI |
| `v2.3.0` | Object Storage & Media | Upload file, media library, S3-compatible storage, presigned URL |
| `v2.4.0` | Redis & Caching | Cache-aside, TTL, invalidation, rate limiting |
| `v2.5.0` | Background Jobs & Messaging | Worker, Redis queue, retry, idempotency, transactional outbox |
| `v2.6.0` | Testing & Observability | Unit/integration testing, logging, metrics, tracing, load testing |
| `v2.7.0` | Deployment & CI/CD | Docker, health checks, migration, GitHub Actions, release & rollback |
| `v3.0.0` | Modular Monolith | Module boundaries, contracts, dependency inversion, domain events |
| `v4.0.0` | Microservices | gRPC, event-driven systems, distributed transactions, service communication |

Roadmap ini dapat berubah apabila saya menemukan konsep yang perlu diperdalam sebelum melanjutkan ke tahap berikutnya.

## 📚 Materi Pembelajaran

Materi dipelajari secara berurutan melalui satu project yang terus dikembangkan:

1. **Fundamental Go:** struct, method, pointer, interface, error handling, dan context.
2. **REST API:** routing, middleware, request binding, validation, dan HTTP response.
3. **Database:** relasi, migrasi, transaction, query dan GORM.
4. **Authentication & Authorization:** login/logout, JWT, RBAC, dan kontrol akses per workspace.
5. **Software Design:** handler–service–repository, interface, dependency injection, dan refactoring.
6. **Backend Infrastructure:** object storage, Redis, queue, workers, dan message broker.
7. **Quality & Operations:** testing, observability, Docker, CI/CD, dan deployment.
8. **Software Architecture:** modular monolith, komunikasi antarmodul, dan microservices.

Setiap tahap diusahakan memiliki **implementasi langsung, percobaan mandiri, dan pengujian**, bukan hanya pembahasan teori.

## 🌿 Git Workflow & Versioning

Saya menggunakan Git untuk mencatat perkembangan belajar, sedangkan **Git tag** menandai milestone yang sudah diselesaikan dan diuji.

Contoh alur:

```bash
# Buat branch untuk fitur atau materi baru
git switch -c feature/workspace-rbac

# Setelah implementasi selesai dan diuji
git add .
git commit -m "feat: add workspace role and permission"

# Setelah perubahan digabungkan ke main, buat tag milestone
git switch main
git pull --ff-only
git tag -a v2.0.0 -m "Workspace and RBAC milestone"
git push origin v2.0.0
```

Nomor versi di roadmap adalah **rencana milestone pembelajaran**. Tag hanya akan dibuat ketika implementasi pada commit terkait benar-benar siap ditandai.

## 🔗 Referensi

- [A Tour of Go](https://go.dev/tour/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Documentation](https://go.dev/doc/)
- [Gin Documentation](https://gin-gonic.com/en/docs/)
- [GORM Documentation](https://gorm.io/docs/)
- [Git Documentation](https://git-scm.com/doc)
- [GitHub Docs — Releases](https://docs.github.com/en/repositories/releasing-projects-on-github/about-releases)

## 📌 Catatan

Repository ini mencerminkan proses belajar saya: kode dapat mengalami perubahan, refactor, ataupun perbaikan seiring bertambahnya pemahaman. **Tujuan utamanya adalah memahami proses membangun backend dengan Go, bukan sekadar menyelesaikan checklist fitur.**
