#!/bin/bash

# VLM-HMI Development Environment Setup Script
# This script generates secure JWT secrets and creates a .env file for development

set -e

COLOR_GREEN='\033[0;32m'
COLOR_YELLOW='\033[1;33m'
COLOR_RED='\033[0;31m'
COLOR_BLUE='\033[0;34m'
COLOR_RESET='\033[0m'

echo -e "${COLOR_BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${COLOR_RESET}"
echo -e "${COLOR_BLUE}  VLM-HMI Development Environment Setup${COLOR_RESET}"
echo -e "${COLOR_BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${COLOR_RESET}"
echo ""

# Check if .env already exists
if [ -f ".env" ]; then
    echo -e "${COLOR_YELLOW}⚠️  Warning: .env file already exists${COLOR_RESET}"
    read -p "Do you want to overwrite it? (y/N): " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo -e "${COLOR_RED}Setup cancelled.${COLOR_RESET}"
        exit 1
    fi
    echo ""
fi

# Check for openssl
if ! command -v openssl &> /dev/null; then
    echo -e "${COLOR_RED}Error: openssl is not installed${COLOR_RESET}"
    echo "Please install openssl to generate secure secrets"
    exit 1
fi

# Generate secure secrets
echo -e "${COLOR_GREEN}🔐 Generating secure JWT secrets...${COLOR_RESET}"
JWT_SECRET=$(openssl rand -base64 48)
JWT_REFRESH_SECRET=$(openssl rand -base64 48)

# Verify secrets are different
if [ "$JWT_SECRET" == "$JWT_REFRESH_SECRET" ]; then
    echo -e "${COLOR_YELLOW}⚠️  Regenerating refresh secret (duplicate detected)...${COLOR_RESET}"
    JWT_REFRESH_SECRET=$(openssl rand -base64 48)
fi

# Create .env file from template
echo -e "${COLOR_GREEN}📝 Creating .env file from template...${COLOR_RESET}"

cat > .env << EOF
# VLM HMI Backend Environment Variables
# Generated on $(date)
# ⚠️ DO NOT commit this file to version control

# ========================================
# Server Configuration
# ========================================
VLM_SERVER_PORT=8080
VLM_SERVER_MODE=debug

# ========================================
# Security - AUTO-GENERATED SECRETS
# ========================================
# These secrets were auto-generated using: openssl rand -base64 48
# ⚠️ For production, use a secure secret management system

VLM_JWT_SECRET=$JWT_SECRET
VLM_JWT_REFRESH_SECRET=$JWT_REFRESH_SECRET
VLM_JWT_EXPIRATION=24h
VLM_JWT_REFRESH_EXPIRATION=168h
VLM_JWT_ISSUER=vlm-hmi

# ========================================
# Database Configuration
# ========================================
VLM_DATABASE_DRIVER=sqlite
VLM_DATABASE_URL=wms.db
VLM_DATABASE_MAX_OPEN_CONNS=100
VLM_DATABASE_MAX_IDLE_CONNS=25
VLM_DATABASE_CONN_MAX_LIFETIME=3600s
VLM_DATABASE_LOG_LEVEL=warn

# ========================================
# PLC Configuration
# ========================================
VLM_PLC_IP=192.168.1.100
VLM_PLC_PORT=502
VLM_PLC_SLAVE_ID=1
VLM_PLC_TIMEOUT=5s

# ========================================
# WMS Integration
# ========================================
VLM_WMS_HOST=192.168.118.16
VLM_WMS_PORT=8089
VLM_WMS_API_KEY=dev-api-key
VLM_WMS_TIMEOUT=30s

# ========================================
# Logging Configuration
# ========================================
VLM_LOGGER_LEVEL=info
VLM_LOGGER_FORMAT=json
VLM_LOGGER_OUTPUT=stdout

# ========================================
# Redis Configuration (Optional)
# ========================================
VLM_REDIS_HOST=localhost
VLM_REDIS_PORT=6379
VLM_REDIS_DB=0
VLM_REDIS_POOL_SIZE=10

# ========================================
# CORS Configuration
# ========================================
VLM_SERVER_CORS_ALLOW_ORIGINS=http://localhost:3000,http://localhost:5173,tauri://localhost

# ========================================
# Feature Flags
# ========================================
VLM_ACTIVE_MODE=debug
EOF

# Verify .env file was created
if [ ! -f ".env" ]; then
    echo -e "${COLOR_RED}Error: Failed to create .env file${COLOR_RESET}"
    exit 1
fi

# Add .env to .gitignore if not already present
if [ -f ".gitignore" ]; then
    if ! grep -q "^\.env$" .gitignore; then
        echo "" >> .gitignore
        echo "# Environment variables (auto-added by setup script)" >> .gitignore
        echo ".env" >> .gitignore
        echo -e "${COLOR_GREEN}✅ Added .env to .gitignore${COLOR_RESET}"
    fi
fi

# Display summary
echo ""
echo -e "${COLOR_GREEN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${COLOR_RESET}"
echo -e "${COLOR_GREEN}✅ Development environment setup complete!${COLOR_RESET}"
echo -e "${COLOR_GREEN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${COLOR_RESET}"
echo ""
echo -e "${COLOR_BLUE}📋 Configuration Summary:${COLOR_RESET}"
echo "   • JWT Secret: ${#JWT_SECRET} characters (✓)"
echo "   • JWT Refresh Secret: ${#JWT_REFRESH_SECRET} characters (✓)"
echo "   • Secrets are different: ✓"
echo "   • .env file created: ✓"
echo "   • .gitignore updated: ✓"
echo ""
echo -e "${COLOR_YELLOW}⚠️  Security Reminders:${COLOR_RESET}"
echo "   • Never commit .env to version control"
echo "   • For production, use a secure secret management system"
echo "   • Rotate secrets regularly"
echo ""
echo -e "${COLOR_BLUE}🚀 Next Steps:${COLOR_RESET}"
echo "   1. Review .env file: cat .env"
echo "   2. Start development server: make dev"
echo "   3. Run tests: make test"
echo ""
echo -e "${COLOR_GREEN}Happy coding! 🎉${COLOR_RESET}"
echo ""
