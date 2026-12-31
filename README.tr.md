<div align="center">

<img src="docs/assets/banner.svg" alt="Vigil v1.3.1 Docker hata izleme aracı" width="100%" />

[English](README.md) · [Etkileşimli demo](https://durangzr.github.io/Vigil/?lang=tr) · [Sürümler](CHANGELOG.md) · [Windows x64](https://github.com/DuranGZR/Vigil/releases/tag/v1.3.1)

</div>

**Vigil** Docker loglarını terminalde izler, tekrarlanan hataları gruplar ve hatanın olası nedenini ilgili kodla birlikte gösterir. Log izlemek token harcamaz. Yapay zekâ analizi ve takip soruları seçtiğin sağlayıcının kotasını kullanabilir.

![Ödeme hatasının dört tekrarından çözüm metnine giden örnek terminal akışı](docs/assets/demo.gif)

*Güncel terminalde örnek veriler kullanıldı. Videodaki süreler, token sayısı ve model yanıtı temsili.*

## Hızlı kurulum

Docker'ı başlat. Go 1.26 veya üstünü kullanıyorsan aşağıdaki komutları çalışan bir Docker projesinin klasöründe çalıştır. Windows x64 paketini indirdiysen `vigil.exe` dosyasını PATH üzerindeki bir klasöre çıkar ve ilk komutu atla.

```sh
go install github.com/DuranGZR/Vigil/cmd/vigil@v1.3.1
vigil init
vigil
```

Kurulum sihirbazında sağlayıcını seç. Yapay zekâ kullanmayacaksan ve daha önce bir sağlayıcı yapılandırmadıysan ikinci adımı atlayabilirsin. Listeden bir Compose projesi veya konteyner seç ve Enter'a bas.

## Ödeme hatasını dene

[Örnek proje](examples/shop-api) tek bir Node servisi çalıştırır. Dışarıya port açmaz. İlk çalıştırmada imajı indirmek için internet gerekebilir.

```sh
git clone --branch v1.3.1 --depth 1 https://github.com/DuranGZR/Vigil.git
cd Vigil/examples/shop-api
docker compose up -d
vigil -c vigil-shop --src . --read-only
```

Üyenin ödemesi 129 olarak hesaplanır. Misafir sepetinde promosyon olmadığı için [42. satır](examples/shop-api/src/orders.ts#L42) hata verir. Her dakika dört kez tekrarlanır. İlk hatayı kaçırdıysan **h** ile son beş dakikayı tara. Bu işlem analiz başlatabilir.

1. Teşhiste ilk ve son görülme zamanlarına, tekrar sayısına ve kanıtlara bak.
2. **p** ile çözüm metnini incele, **y** ile kopyala. Cursor, Claude Code veya Codex'e yapıştır. Önerilen değişiklikleri uygulamadan önce gözden geçir.
3. Örnekte `cart.promo.discount` yerine `(cart.promo?.discount ?? 0)` kullan. **q** ile çık, `docker compose restart api` çalıştır. Birkaç saniye sonra `docker compose logs --since 10s api` çıktısında 129 ve 139 değerlerini görmelisin.
4. Örneği kapatmak için aynı klasörde `docker compose down` çalıştır.

## Sağlayıcılar ve maliyet

| Seçim | İşleme | Gereksinim |
|---|---|---|
| Gemini | Bulut | [AI Studio](https://aistudio.google.com/apikey) anahtarı |
| Ollama | Yerel | Ollama'yı başlat ve `ollama pull qwen2.5-coder:3b` çalıştır |
| OpenAI | Bulut | API anahtarı ve model erişimi |
| OpenRouter | Bulut | API anahtarı ve erişilebilir model kimliği |

Varsayılan otomatik analiz sınırı dakikada beş olaydır. Aynı hata için bekleme süresi 60 saniyedir. Tek analiz birden fazla model isteği gönderebilir. Token sayısındaki **+** değerin alt sınır olduğunu, **?** kullanımın bildirilmediğini gösterir.

## Gizlilik

Model seçili logları, kod parçalarını, Git değişikliklerini ve konteyner bilgilerini alabilir. Maskeleme bazı sırları kaçırabilir. Kaynak klasörünü `--src` ile sınırla. Paylaşmadan önce raporu kontrol et. Yerel analiz için Ollama kullan.

Yapay zekâ araçları dosya düzenleyemez veya komut çalıştıramaz. Yeniden başlatma için kullanıcı onayı gerekir. `--read-only` yeniden başlatmayı, geçmiş kaydını ve kalıcı susturma kurallarını kapatır. Bulut istekleri devam edebilir. [Güvenlik politikası](SECURITY.md)

## Kısayollar

| Tuş | İşlem |
|---|---|
| `/`, `Enter` | Proje ara, Enter ile aramayı bitir, tekrar Enter ile bağlan |
| `s`, `c` | Seçim ekranında kaynak erişimini değiştir, izlerken servisi filtrele. c ile proje değiştir |
| `Tab`, `j/k`, `←/→`, `z` | Panel değiştir, kaydır, uzun satırda gezin, büyüt |
| `p`, `y/Y`, `?` | Önizle, tam veya kısa metni kopyala, ek soru sor |
| `x`, `a`, `h` | Analizi iptal et, yeniden dene, son logları tara |
| `d`, `U`, `D` | Kaydı kaldır, son kaldırmayı geri al, filtre yoksa tümünü temizle |
| `i/u`, `l`, `o` | Sustur veya yönet, logları kopyala, editörde aç |
| `R`, `H`, `q` | Onayla yeniden başlat, yardım, çıkış |

## Ayarlar ve sorun giderme

Komut satırı seçenekleri önceliklidir. Ardından süreç ortamı, proje kökündeki `.env`, işletim sisteminin kullanıcı ayarları ve `~/.vigil/.env` okunur. Özel sağlayıcının adresini ve anahtarını aynı ayar kaynağında tut. Proje değiştirince kod erişimi kapanır. **s** ile doğru klasörü tekrar etkinleştir.

- **Liste boşsa** aynı terminalde `docker ps` ve `vigil list` çalıştır.
- **Analiz gelmiyorsa** `vigil version` ile modeli ve adresi kontrol et. `vigil init` ile ayarları yenile. Yerel model için `ollama list` çıktısına bak.
- **Kod görünmüyorsa** `vigil --src .` komutunu proje kökünde çalıştır.
- **Rapor yoksa** yazma iznini ve geçmiş ayarlarını kontrol et. `vigil history --src .` ile raporları listele.

[Ayarlar](README.md#configuration) · [Mimari](README.md#architecture) · [Katkı ve testler](README.md#development) · [MIT lisansı](LICENSE)
