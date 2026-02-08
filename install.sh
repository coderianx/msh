#!/bin/bash
# Maestro Shell Kurulum Script'i
# Bu script msh'yi sistem shell'i olarak kurar

set -e

echo "=========================================="
echo "Maestro Shell (msh) Kurulum Script'i"
echo "=========================================="
echo ""

# Renk tanımları
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Hata kontrolü
error_exit() {
    echo -e "${RED}❌ Hata: $1${NC}"
    exit 1
}

success() {
    echo -e "${GREEN}✓ $1${NC}"
}

info() {
    echo -e "${BLUE}ℹ $1${NC}"
}

warning() {
    echo -e "${YELLOW}⚠ $1${NC}"
}

# Adım 1: Projeyi derle
echo ""
info "Adım 1: msh'yi derlemek..."
cd "$(dirname "$0")" || error_exit "Proje dizinine gidilemiyor"

if ! command -v go &> /dev/null; then
    error_exit "Go yüklü değil. Lütfen Go'yu kurun: https://golang.org/dl"
fi

go build -o msh || error_exit "Derleme başarısız"
success "msh başarıyla derlendi"

# Adım 2: Shell'i sisteme taşı
echo ""
info "Adım 2: msh'yi /usr/local/bin'e taşımak..."

if sudo cp ./msh /usr/local/bin/msh; then
    success "msh /usr/local/bin/msh'ye kopyalandı"
else
    error_exit "Kopyalama başarısız (sudo gerekli)"
fi

if sudo chmod +x /usr/local/bin/msh; then
    success "Yürütme izni verildi"
else
    error_exit "İzin verme başarısız"
fi

# Adım 3: Konfigürasyon dosyalarını doğrula
echo ""
info "Adım 3: Konfigürasyon dosyaları doğrulanıyor..."

mkdir -p ~/.config/msh 2>/dev/null || error_exit "Konfigürasyon dizini oluşturulamıyor"
success "Konfigürasyon dizini hazır: ~/.config/msh"

# Adım 4: Varsayılan shell değişikliğini öner
echo ""
info "Adım 4: Varsayılan Shell Ayarı"
echo ""
echo "Mevcut shell: $SHELL"
echo ""
echo "msh'yi varsayılan shell'i yapmak için:"
echo ""
echo "  ${BLUE}chsh -s /usr/local/bin/msh${NC}"
echo ""
echo "veya root için:"
echo ""
echo "  ${BLUE}sudo chsh -s /usr/local/bin/msh${NC}"
echo ""

read -p "Şimdi varsayılan shell'i değiştirmek ister misiniz? (e/h) " -n 1 -r
echo ""

if [[ $REPLY =~ ^[Ee]$ ]]; then
    if chsh -s /usr/local/bin/msh; then
        success "Varsayılan shell msh olarak ayarlandı"
        success "Yeni shell'i test etmek için bir yeni terminal açın"
    else
        warning "Varsayılan shell değişikliği iptal edildi"
        warning "Daha sonra 'chsh -s /usr/local/bin/msh' komutunu çalıştırabilirsiniz"
    fi
else
    warning "Varsayılan shell değiştirilmedi"
    warning "Daha sonra 'chsh -s /usr/local/bin/msh' komutunu çalıştırabilirsiniz"
fi

# Adım 5: Bilgi mesajları
echo ""
echo "=========================================="
echo "✓ Kurulum Tamamlandı!"
echo "=========================================="
echo ""
echo "📝 Konfigürasyon dosyaları:"
echo "   • ~/.config/msh/mshrc    (Ana konfigürasyon)"
echo "   • ~/.config/msh/profile  (Login profili)"
echo ""
echo "📊 Komut geçmişi:"
echo "   • ~/msh/.msh_history     (Komut geçmişi)"
echo ""
echo "🔧 msh'yi test etmek için:"
echo "   ${BLUE}/usr/local/bin/msh${NC}"
echo ""
echo "📚 Daha fazla bilgi için:"
echo "   ${BLUE}cat $(dirname "$0")/SHELL_SETUP.md${NC}"
echo ""
echo "💡 İpuçları:"
echo "   • 'alias' komutu ile aliasları görüntüleyin"
echo "   • 'export' komutu ile ortam değişkenlerini ayarlayın"
echo "   • 'history' komutu ile geçmiş komutları görüntüleyin"
echo "   • 'config' komutu ile konfigürasyon bilgisini görüntüleyin"
echo ""
