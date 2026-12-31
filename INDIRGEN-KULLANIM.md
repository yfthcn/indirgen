# İndirgen — Kurulum, kullanım ve kaldırma

> Yapıştır, indir. Sürüm: **1.2.0** (31 Aralık 2026)
> Repo: https://github.com/yfthcn/indirgen · Site: https://yfthcn.github.io/indirgen/

yt-dlp ve gallery-dl'i tek web arayüzünde toplayan, kendi bilgisayarında ya da sunucunda çalışan tek kişilik medya indirici. Tek Go binary'si, bağımlılık yok, hesap ve telemetri yok. Motorları (yt-dlp, gallery-dl, ffmpeg, Deno) kendisi kurar ve günceller.

---

## 1. Kurulum

### 1.1 Linux (yerel kurulum, önerilen)

```sh
curl -fsSL https://github.com/yfthcn/indirgen/releases/latest/download/install.sh | sh
```

Betik ne yapar:
1. Makinenin mimarisine uygun binary'yi (`linux-amd64` / `linux-arm64`) indirir. İndirme `~/.cache` üzerinden yapılır, `/tmp` kullanılmaz (bazı sistemlerde `noexec`).
2. `SHA256SUMS` ile doğrular; uyuşmazsa durur.
3. `indirgen install` çalıştırır:
   - programı `~/.local/bin/indirgen` yoluna kopyalar,
   - systemd **kullanıcı** servisini yazar ve başlatır,
   - `loginctl enable-linger` ile oturum açmadan da açılışta başlamasını sağlar,
   - uygulama menüsüne "İndirgen" girişi ekler.

`sudo` gerekmez, ev klasörü dışına hiçbir şey yazılmaz. Root ile çalıştırılırsa reddeder.

Seçenekler:
```sh
curl -fsSL …/install.sh | sh -s -- -no-linger      # açılışta otomatik başlamasın
INDIRGEN_VERSION=v1.2.0 sh install.sh              # belirli bir sürüm
INDIRGEN_DOWNLOAD_URL="file://$PWD" sh install.sh  # yerel klasördeki dosyalardan kur
```

Kurulumdan sonra: **http://127.0.0.1:8899**

### 1.2 Docker (sunucu için önerilen)

```sh
mkdir indirgen && cd indirgen
curl -fsSLO https://raw.githubusercontent.com/yfthcn/indirgen/main/compose.yaml
curl -fsSL  https://raw.githubusercontent.com/yfthcn/indirgen/main/.env.example -o .env
mkdir -p data downloads          # kendi kullanıcınla, ilk başlatmadan önce
docker compose up -d
docker compose exec indirgen indirgen token
```

- **İlk giriş:** Token bağlantı eklemeye ve indirmeye yeter; ayarlar için eşleştirilmiş tarayıcı gerekir ve Docker'da tarayıcı "bu bilgisayar" sayılmaz (Docker ağından gelir). İlk eşleştirme için `docker compose exec indirgen indirgen pair` çalıştır: kısa kodu ve eşleştirme bağlantısını yazar (5 dakika geçerli, tek kullanımlık). Kodu giriş ekranında "Eşleştirme kodu" sekmesine yaz ya da bağlantıyı aç. Bağlantı konteynerin kendi adresini taşır; açılmazsa kodu kullan.
- İmaj: `ghcr.io/yfthcn/indirgen` (amd64 ve arm64). İçinde yalnızca İndirgen var; motorlar `./data` içine iner ve orada güncellenir.
- `.env`: `PUID`, `PGID`, `INDIRGEN_BIND` (varsayılan `127.0.0.1`), `INDIRGEN_PORT`, klasörler, `TZ`, `INDIRGEN_ALLOWED_HOSTS`, `INDIRGEN_TAG`.
- Makineye özel büyük değişiklikler (ör. yalnızca VPN adresinde yayınlama, kaynak sınırları) `compose.override.yaml` içine yazılır. Git bu dosyayı yok sayar. Örnek: `compose.override.example.yaml`.
- **Docker'ın yayınladığı portlar ufw'yi atlar.** `INDIRGEN_BIND` değerini bilerek genişlet.
- `network_mode: host` ile İndirgen tek bir LAN/VPN adresinde dinliyorsa (`compose.override.example.yaml` içindeki alternatif blok), komutlara o adresi ver: `indirgen pair -listen <adres>` ve `indirgen health -listen <adres>`. Sunucunun kendisinden o adrese gelen istek "bu bilgisayar" sayılır.
- Konteyner sunucunun adını bilmez: IP ile aç ya da kullandığın adları `INDIRGEN_ALLOWED_HOSTS` içine yaz.
- arm64 imajında gallery-dl yok (gallery-dl'in hazır binary'si yalnızca amd64 için var). Videolar çalışır; galeriler ve Instagram için amd64 gerekir.

### 1.3 Windows ve macOS (Docker Desktop, deneysel)

Yerel kurulum yalnızca Linux'ta var. Windows ve macOS'ta aynı Docker imajı Docker Desktop'ta çalışır. **Test edilmedi.**

Windows (PowerShell):
```powershell
New-Item -ItemType Directory -Force indirgen | Out-Null; Set-Location indirgen
curl.exe -fsSLO https://raw.githubusercontent.com/yfthcn/indirgen/main/compose.yaml
curl.exe -fsSLO https://raw.githubusercontent.com/yfthcn/indirgen/main/.env.example
Copy-Item .env.example .env
New-Item -ItemType Directory -Force data, downloads | Out-Null
docker compose up -d
docker compose exec indirgen indirgen token
```

Farklar:
- Firefox girişleri kullanılamaz, `cookies.txt` içe aktarılmalı.
- Telefondan erişim için `.env` içinde `INDIRGEN_BIND=0.0.0.0` ve işletim sisteminin güvenlik duvarında port izni gerekir.
- Docker Desktop'ta "oturum açılınca başlat" açık olmalı.
- Apple Silicon'da galeriler için `compose.override.yaml` içine `platform: linux/amd64` (Rosetta).

macOS'taki `install.sh` artık hiçbir şey indirmeden "Docker kullan" mesajıyla çıkar.

### 1.4 Kaynaktan

```sh
git clone https://github.com/yfthcn/indirgen && cd indirgen
go build -o indirgen .       # Go 1.26 veya üstü
./indirgen install           # ya da sadece ./indirgen (terminalde çalıştırır)
```

---

## 2. Komutlar

```text
indirgen install [-no-linger]                               kur: ~/.local/bin, kullanıcı servisi, menü girişi
indirgen uninstall [-purge [-yes]]                          kaldır (-purge: ayarlar da; indirilenler asla)
indirgen status                                             kurulum ve çalışma durumu
indirgen [serve] [-listen addr] [-data dir] [-library dir]  web arayüzünü başlat
indirgen engines [update|force]                             motor durumu / güncelle
indirgen token                                              erişim token'ını göster
indirgen update                                             İndirgen'i en son sürüme güncelle
indirgen pair [-listen addr]                                eşleştirme kodu ve bağlantısı (Docker'da ilk giriş)
indirgen health [-listen addr]                              çalışıyor mu (Docker healthcheck)
indirgen version
indirgen help
```

- `-listen` ve `-library` yalnızca o çalıştırma için geçerlidir; kalıcı ayar `config.json` içindedir.
- `install`, `-listen` ve `-library` bayraklarını reddeder (kalıcı ayarlar arayüzden değiştirilir).

Servis yönetimi (yerel kurulum):
```sh
systemctl --user status indirgen
systemctl --user restart indirgen
systemctl --user stop indirgen
journalctl --user -u indirgen -f          # canlı kayıtlar
```

Kısayolu, depodaki `indirgen.sh` (kurulu servisi yönetir; servis yoksa nasıl kurulacağını söyler):
```sh
./indirgen.sh                  # çalışıyorsa durdurur, durmuşsa başlatır
./indirgen.sh start            # başlatır, arayüz yanıt verene kadar bekler
./indirgen.sh stop | restart | status
./indirgen.sh open             # http://127.0.0.1:8899 tarayıcıda
./indirgen.sh logs             # canlı kayıtlar
```

Docker:
```sh
docker compose logs -f
docker compose restart
docker compose exec indirgen indirgen status
```

Ortam değişkenleri: `INDIRGEN_DATA` (veri klasörü), `INDIRGEN_ALLOWED_HOSTS`, `GITHUB_TOKEN` (isteğe bağlı, API sınırı için), `NO_COLOR`.

---

## 3. Güncelleme

| Ne | Nasıl |
|---|---|
| İndirgen (yerel) | Ayarlar → Hakkında → **Güncelle**, ya da `indirgen update`. Yeni binary `SHA256SUMS` ile doğrulanır, deneme çalıştırması yapılır, yerine konur, servis yeniden başlar. Eskisi `indirgen.old` olarak kalır. |
| İndirgen (Docker) | `docker compose pull && docker compose up -d` |
| Motorlar | Kendiliğinden, 6 saatte bir. Her motor doğrulanır ve denenir, önceki sürüm tek tıkla geri alınabilir. ffmpeg'in aynı sürümdeki günlük yeniden derlemeleri atlanır (en fazla ayda bir). |
| YouTube bozulursa | Ayarlar → Motorlar → yt-dlp → **Nightly**. Düzelince **Kararlı**'ya dön. |
| Eklenti | Yeni zip'i aynı klasöre aç, tarayıcıda eklentiyi yenile. Eklentinin sürüm numarası uygulamadan bağımsızdır; yalnızca kodu değişince artar. |

GitHub istek sınırı (saatte 60, IP başına) dolarsa arayüz "GitHub istek sınırı doldu, HH:MM'de tekrar denenecek" der ve o saate kadar istek atmaz. Motorlar çalışmaya devam eder.

---

## 4. Kaldırma

```sh
indirgen uninstall           # program, servis, menü girişi ve künye silinir; ayarlar kalır
indirgen uninstall -purge    # ayarlar, motorlar, kuyruk, çerezler, oturumlar ve taşıma yedeği de silinir
indirgen uninstall -purge -yes   # onay sormadan
```

- **İndirilen dosyalara asla dokunulmaz.** Arşiv veri klasörünün içindeyse `-purge` arşivi korur ve bunu ekrana yazar.
- `-purge` yalnızca İndirgen'e ait görünen klasörü siler; ev klasörü, `/`, XDG kökleri ya da içinde `config.json`/`jobs.json` olmayan bir klasör verilirse reddeder.
- Docker: `docker compose down`, sonra istersen `./data` klasörünü sil.

---

## 5. Dosyalar nerede

| Ne | Yerel kurulum | Docker |
|---|---|---|
| Program | `~/.local/bin/indirgen` | imaj |
| Ayarlar, motorlar, kuyruk, çerezler | `~/.local/share/kaktusdev/indirgen/` | `./data` |
| Servis | `~/.config/systemd/user/indirgen.service` | `compose.yaml` |
| Menü girişi | `~/.local/share/applications/indirgen.desktop` | – |
| Künye (kurulu uygulamalar kaydı, Buyruk okur) | `~/.local/share/kunye/indirgen.toml` | – |
| İndirilenler | `~/Downloads/İndirgen` (Ayarlar → Arşiv klasörü) | `./downloads` |
| Kayıtlar | `journalctl --user -u indirgen -f` | `docker compose logs -f` |

`$XDG_DATA_HOME` tanımlıysa `~/.local/share` yerine o kullanılır. 1.1.0'dan önce veri klasörü `~/.local/share/indirgen/` idi; 1.1.0 servisi ilk açılışta (ya da `indirgen install`) onu kendiliğinden yeni yerine taşır; kurulu motorlar çalışmaya devam eder, 1.0'ın kurduğu servis yeni klasöre göre yeniden yazılır. Taşımadan önce motorlar ve geçici indirme klasörleri (`engines/`, `parts/`, `temp/`) dışındaki her şeyin yedeğini `~/.local/share/kaktusdev/indirgen-yedek-<tarih>.zip` olarak yazar (her şey yerindeyse silebilirsin; `uninstall -purge` onu da siler). Eski klasörü kullanan bir İndirgen hâlâ çalışıyorsa hiçbir şey taşınmaz: önce onu durdur (`install` çalışan servisi kendisi durdurur). Taşıma olmazsa İndirgen açılmaz, nedenini yazar; eski klasör olduğu gibi kalır, yedek silinir. `token`, `engines`, `update`, `status` ve `uninstall` veriyi taşımaz, nerede duruyorsa oradan okur.

Veri klasörünün içeriği: `config.json` (ayarlar ve token), `jobs.json` (kuyruk/geçmiş), `subscriptions.json`, `telegram.json`, `sessions.json` (oturumlar, yalnızca SHA-256 özetleri), `api-cache.json` (GitHub ETag önbelleği), `cookies/` (site başına, 0600), `archive/` (`yt-dlp.txt`, `gallery-dl.sqlite3`: "indirildi/görüldü" kayıtları), `engines/`, `parts/`, `temp/`.

Arşiv klasörü (Ayarlar → Arşiv klasörü) yazılabilen her klasör olabilir: ev klasörü, `/media`, `/mnt` ya da `/data`, `/tank` gibi bir disk. Olamayanlar: gizli klasörler (adı nokta ile başlayan, ör. `~/.ssh`), sistem klasörleri ve altları (`/etc`, `/usr`, `/var`, `/boot`, `/root`, `/proc`, `/sys`, `/dev`, `/bin`, `/sbin`, `/lib`, `/lib64`, `/opt`; ev klasörü bunlardan birinin altındaysa ev klasörü yine seçilebilir), `/` ve İndirgen'in veri klasörü. Sembolik bağlantının gösterdiği yer de aynı kurallara uyar. Yeni klasör yeniden başlatınca kullanılır; Docker'da klasör `compose.yaml`'dan gelir, burada değiştirilmez.

---

## 6. Erişim ve güvenlik

- **Varsayılan: yalnızca bu bilgisayar** (`127.0.0.1:8899`), şifre yok.
- **Ağ erişimi:** Ayarlar → Telefon ve eklenti → Ağ erişimi. `listen` `0.0.0.0:8899` olur. Bundan sonra başka cihazlar **erişim token'ı** ister. Bu bilgisayardan gelen istekler token istemez.
- Token: `indirgen token`. Giriş büyük/küçük harfe duyarsız (iPhone baş harfi büyütse de çalışır).
- Token tek başına (iPhone Kestirmesi, eklenti) bağlantı ekler, kuyruğu ve dosyaları getirir. Ayarlar, arşiv klasörü, yedek, Telegram, çerezler, ağ erişimi, telefon bağlama ve bağlı cihazlar yalnızca bu bilgisayardan ya da QR / eşleştirme koduyla eşleştirilmiş bir cihazdan yönetilir. Token ile oturum açmış tarayıcı bağlantı ekler ve indirir, ayarları değiştiremez; ayarlar için cihazı QR ile eşleştir (6.1).
- İndirgen yalnızca IP adreslerine, `localhost`'a ve bilgisayarın kendi adına (`ad`, `ad.local`, `ad.lan`) yanıt verir; DNS rebinding saldırılarını engeller. Başka bir adla açacaksan `config.json` → `allowed_hosts` ya da `INDIRGEN_ALLOWED_HOSTS`.
- **İnternete doğrudan açma.** Ev ağı ya da VPN (WireGuard, Tailscale) üzerinden kullan.

### 6.1 Telefonu bağlama

Ayarlar → Telefon ve eklenti → **Telefonu bağla**:
- **QR:** Kamera ile okut → "Bu cihazı İndirgen'e bağla" düğmesine bas. Kod 5 dakika geçerli, tek kullanımlık. Bağlantıyı açmak kodu harcamaz; yalnızca düğme harcar. (iPhone'un Kod Tarayıcı'sı kendi tarayıcısında açar; önce "Safari'de aç", sonra düğme.)
- **Kısa kod:** `ABCD-EFGH` biçiminde; giriş ekranında "Eşleştirme kodu" sekmesine yazılır. Ana ekran uygulamasında bu sekme varsayılandır (ana ekran uygulamasının çerezleri Safari'den ayrıdır).
- **Ana ekran uygulaması:** Safari → Paylaş → Ana Ekrana Ekle. Safari çubukları olmadan tam ekran açılır.

### 6.2 Bağlı cihazlar

Ayarlar → Telefon ve eklenti → **Bağlı cihazlar**: her oturum (cihaz adı, giriş yolu, ilk/son görülme, IP). Satır başına **Çıkış yaptır**, **Diğer tüm cihazları çıkar**, **Token'ı yenile** (bütün oturumları kapatır, Telegram sohbetlerinin eşleşmesini kaldırır; iPhone Kestirmesi ve eklentideki token'ın da güncellenmesi gerekir). Oturumlar 90 gün kullanılmazsa silinir. Bu bilgisayar listede görünmez.

### 6.3 Güvenlik duvarı (ufw) ve VPN

```sh
sudo ufw allow from 192.168.0.0/16 to any port 8899 proto tcp       # ev ağı
sudo ufw allow in on <wg-arayüzü> to any port 8899 proto tcp         # VPN arayüzü
sudo ufw allow in on <wg-arayüzü> from <telefonun-VPN-IP'si>          # yalnızca telefona tam erişim
```

WireGuard arayüzünün adını bul: `ip -br a` (VPN adresinin yazdığı satır, çoğunlukla `wg0`). VPN sunucusu istemciler arası trafiği kısıtlıyorsa telefon → bilgisayar izni orada da verilmeli.

---

## 7. Kullanım

### 7.1 Ana akış
Linki yapıştır → **Getir** → kart: tür, başlık, kalite/biçim seçenekleri → **İndir**. Hedef: **Arşiv** (kalıcı) ya da **Tarayıcı** (geçici; `temp_retention_hours` sonra silinir).

Aynı içerik farklı linkle gelse de tanınır (youtu.be, `watch?v=`, Shorts, `?si=`, `?igsh=`, twitter.com/x.com, TikTok kısa linkleri `vm.`/`vt.`/`/t/`). Diskte varsa yeniden indirilmez, "Zaten indirilmiş" der. Zorla indirmek için Telegram'da `/yeniden`, API'de `force`.

### 7.2 Abonelikler
Kanal/oynatma listesi/profil/galeri kartında **Abone ol** → pencere:
- Kontrol aralığı: 1, 3, 6, 12, 24, 72 saat, haftada bir (varsayılan 6 saat)
- Son N öğe: 5, 10, 25, 50, 100 (varsayılan 10)
- **"Mevcutları indirme, sadece bundan sonrakiler"**: ilk kontrol hiçbir şey indirmez, son N öğeyi "görüldü" olarak işaretler.

Her kontrol yalnızca en yeni N öğeye bakar; arşivde olanlar atlanır. İndirme arşivi bütün abonelikler için ortaktır. Kontroller yalnızca İndirgen çalışırken yapılır; kapalıyken zamanı gelen kontrol açılışta yapılır. YouTube için `…/@kanal/videos` adresine abone ol. Aralık ve N, Abonelikler sekmesindeki karttan değiştirilir.

### 7.3 Telegram
Ayarlar → Telegram: @BotFather ile bot oluştur (`/newbot`), token'ı yapıştır, tek kullanımlık bağlantıyla sohbeti eşleştir. Link gönder; bitince bildirir, 50 MB'a kadar dosyayı yollar.
- `/durum` kuyruk · `/gecici <link>` geçici klasöre · `/gece <link>` gece saatlerinde · `/yeniden <link>` zorla yeniden indir.
Bir bot tek bir İndirgen tarafından okunabilir.

### 7.4 iPhone Kestirmesi
Ağ erişimini aç; Ayarlar'da adres ve token ile adım adım rehber var. "İndirgen'e gönder" ve "Telefona indir" (bitince videoyu Fotoğraflar'a kaydeder; `?wait=1`).

### 7.5 Tarayıcı eklentisi
Release'teki `indirgen-extension-chrome-*.zip` / `…-firefox-*.zip`.
- Chrome/Edge: `chrome://extensions` → Geliştirici modu → Paketlenmemiş öğe yükle. Kalıcıdır; açtığın klasörü silme.
- Firefox: `about:debugging` → Geçici eklenti yükle. **Firefox kapanınca silinir** (imzasız eklenti). Kalıcı çözüm: Mozilla unlisted imzalama (yapılmadı).
- Araç çubuğu düğmesi, sağ tık menüsü, Alt+Shift+I.

### 7.6 Girişler (Instagram, X, üyelik isteyen videolar)
- **Firefox girişleri** (yalnızca yerel kurulum): Ayarlar → Çerezler → "Firefox'taki girişleri kullan". Snap ve Flatpak Firefox da bulunur. Her indirme yalnızca kendi sitesinin çerezlerini alır; YouTube ve Google çerezleri hiç kullanılmaz.
- **cookies.txt:** Netscape biçimi ya da Cookie-Editor JSON; seçtiğin siteler site başına dosya olarak (0600) saklanır. İçe aktarılan dosya Firefox'tan önceliklidir.

### 7.7 Diğer ayarlar
Hız sınırı (toplam MB/s), gece saatleri (`01:00–07:00`), düşük disk koruması (`min_free_mb`, varsayılan 1024), eşzamanlılık (`concurrency` 3, `per_host` 2), arşiv düzeni (`site`: `Site/Kanal/tarih - başlık [id].ext` ya da `flat`), altyazı dilleri (`tr.*,en.*`), bot koruması (Instagram istek temposu), masaüstü bildirimleri, tema, dil (TR/EN).

### 7.8 Yedek ve geri yükleme
Ayarlar → Yedek: tek ZIP (ayarlar, abonelikler, çerezler, Telegram eşleşmesi, "zaten indirildi" kayıtları). **Token ve bot anahtarı içerir; gizli tut.** Oturumlar yedeğe girmez. Geri yükleme kurulduğu yerin adresini ve arşiv klasörünü korur; laptop yedeği Docker'a olduğu gibi taşınır.

Bilgisayarı yeniden kurduktan sonra: tek satırla kur, ZIP'i geri yükle.

---

## 8. API (Kestirme, eklenti, betikler için)

```sh
# kuyruğa ekle (JSON ya da düz metin; metindeki bütün linkler)
curl -H "Authorization: Bearer $TOKEN" -d '{"url":"https://youtu.be/…","mode":"library"}' http://HOST:8899/api/add
# bitene kadar bekle, dosyayı al
curl -H "Authorization: Bearer $TOKEN" -o video.mp4 "http://HOST:8899/api/add?wait=1" -d 'https://youtu.be/…'
```
Alanlar: `url`, `mode` (`library|temp`), `preset` (`best|compat|mp3|audio`), `night`, `force`. Bu bilgisayardan gelen istekler token istemez.

---

## 9. Sorun giderme

| Belirti | Neden / çözüm |
|---|---|
| Telefondan açılmıyor | `ss -ltnp | grep 8899` → `0.0.0.0:8899` olmalı; `sudo ufw status | grep 8899`; telefon aynı ağda mı. |
| VPN'den açılmıyor | ufw kuralı doğru arayüzde mi (`ip -br a`); VPS'ten `curl -s -o /dev/null -w '%{http_code}\n' http://<pc-vpn-ip>:8899/` → `200` olmalı; değilse PC ufw. 200 ise VPN sunucusundaki istemciler arası kural. |
| "Bağlantı geçersiz" | QR/kısa kod kullanıldı ya da 5 dakika doldu; yenisini üret. |
| 421 "bu adres İndirgen'e tanıtılmamış" | Ad ile açılıyor; `allowed_hosts`'a ekle ya da IP ile aç. |
| Port kullanımda | İndirgen zaten çalışıyor olabilir: `indirgen status`. |
| YouTube "Sign in to confirm you're not a bot" | Aynı IP'den çok istek; birkaç saat bekle, gerekirse yt-dlp Nightly. |
| Motorlar: "GitHub istek sınırı doldu" | Geçici; belirtilen saatte kendisi dener. Sık oluyorsa `GITHUB_TOKEN`. |
| Docker `unauthorized` | Paket private ya da eski giriş: `docker logout ghcr.io`. |
| Firefox eklentisi kayboldu | Geçici eklenti; yeniden yükle (imzalama yapılana kadar). |
