# Script para instalar dependências e executar o frontend

Write-Host "🚀 Configurando Frontend do Crypto Chat..." -ForegroundColor Cyan

# Verificar se Node.js está instalado
try {
    $nodeVersion = node --version
    Write-Host "✅ Node.js encontrado: $nodeVersion" -ForegroundColor Green
} catch {
    Write-Host "❌ Node.js não encontrado. Por favor, instale o Node.js 18+ primeiro." -ForegroundColor Red
    Write-Host "Download: https://nodejs.org/" -ForegroundColor Yellow
    exit 1
}

# Verificar se estamos na pasta correta
if (!(Test-Path "package.json")) {
    Write-Host "❌ Arquivo package.json não encontrado. Execute este script na pasta frontend." -ForegroundColor Red
    exit 1
}

Write-Host "📦 Instalando dependências..." -ForegroundColor Yellow
npm install

if ($LASTEXITCODE -eq 0) {
    Write-Host "✅ Dependências instaladas com sucesso!" -ForegroundColor Green
    Write-Host ""
    Write-Host "🎨 Frontend configurado com:" -ForegroundColor Cyan
    Write-Host "  • React 18 + TypeScript" -ForegroundColor White
    Write-Host "  • Tailwind CSS (paleta preta metálica)" -ForegroundColor White  
    Write-Host "  • Design responsivo inspirado no Perssua" -ForegroundColor White
    Write-Host "  • WebSocket para comunicação em tempo real" -ForegroundColor White
    Write-Host ""
    Write-Host "🌐 Iniciando servidor de desenvolvimento..." -ForegroundColor Yellow
    Write-Host "Acesse: http://localhost:3000" -ForegroundColor Green
    Write-Host ""
    
    npm run dev
} else {
    Write-Host "❌ Erro na instalação das dependências." -ForegroundColor Red
    exit 1
}

