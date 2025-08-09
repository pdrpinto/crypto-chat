#!/bin/bash

# Script para instalar dependências e executar o frontend

echo "🚀 Configurando Frontend do Crypto Chat..."

# Verificar se Node.js está instalado
if command -v node &> /dev/null; then
    NODE_VERSION=$(node --version)
    echo "✅ Node.js encontrado: $NODE_VERSION"
else
    echo "❌ Node.js não encontrado. Por favor, instale o Node.js 18+ primeiro."
    echo "Download: https://nodejs.org/"
    exit 1
fi

# Verificar se estamos na pasta correta
if [ ! -f "package.json" ]; then
    echo "❌ Arquivo package.json não encontrado. Execute este script na pasta frontend."
    exit 1
fi

echo "📦 Instalando dependências..."
npm install

if [ $? -eq 0 ]; then
    echo "✅ Dependências instaladas com sucesso!"
    echo ""
    echo "🎨 Frontend configurado com:"
    echo "  • React 18 + TypeScript"
    echo "  • Tailwind CSS (paleta preta metálica)"
    echo "  • Design responsivo inspirado no Perssua"
    echo "  • WebSocket para comunicação em tempo real"
    echo ""
    echo "🌐 Iniciando servidor de desenvolvimento..."
    echo "Acesse: http://localhost:3000"
    echo ""
    
    npm run dev
else
    echo "❌ Erro na instalação das dependências."
    exit 1
fi

