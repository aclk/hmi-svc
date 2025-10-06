#!/bin/bash

# Security Configuration Validation Script
# This script validates that security configurations are properly set

set -e

COLOR_GREEN='\033[0;32m'
COLOR_YELLOW='\033[1;33m'
COLOR_RED='\033[0;31m'
COLOR_BLUE='\033[0;34m'
COLOR_RESET='\033[0m'

echo -e "${COLOR_BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${COLOR_RESET}"
echo -e "${COLOR_BLUE}  VLM-HMI Security Configuration Validation${COLOR_RESET}"
echo -e "${COLOR_BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${COLOR_RESET}"
echo ""

ERRORS=0
WARNINGS=0

# Function to check environment variable
check_env_var() {
    local var_name=$1
    local min_length=$2
    local var_value="${!var_name}"

    if [ -z "$var_value" ]; then
        echo -e "${COLOR_RED}❌ FAIL: $var_name is not set${COLOR_RESET}"
        ((ERRORS++))
        return 1
    fi

    if [ ${#var_value} -lt $min_length ]; then
        echo -e "${COLOR_YELLOW}⚠️  WARN: $var_name is too short (${#var_value} chars, minimum $min_length)${COLOR_RESET}"
        ((WARNINGS++))
        return 1
    fi

    echo -e "${COLOR_GREEN}✅ PASS: $var_name is set (${#var_value} chars)${COLOR_RESET}"
    return 0
}

# Function to check unsafe defaults
check_unsafe_default() {
    local var_name=$1
    local var_value="${!var_name}"
    local unsafe_values=("your-secret-key" "your-refresh-secret" "your-super-secret-jwt-key" "your-super-secret-jwt-key-minimum-32-characters" "your-super-secret-refresh-key-minimum-32-characters" "dev_secret_key_minimum_32_chars_required_please_change_me" "dev_refresh_key_minimum_32_chars_must_be_different")

    for unsafe in "${unsafe_values[@]}"; do
        if [ "$var_value" == "$unsafe" ]; then
            echo -e "${COLOR_RED}❌ FAIL: $var_name is using unsafe default value '$unsafe'${COLOR_RESET}"
            ((ERRORS++))
            return 1
        fi
    done

    return 0
}

echo -e "${COLOR_BLUE}📋 Checking Required Environment Variables...${COLOR_RESET}"
echo ""

# Check JWT_SECRET
check_env_var "VLM_JWT_SECRET" 32
check_unsafe_default "VLM_JWT_SECRET"

# Check JWT_REFRESH_SECRET
check_env_var "VLM_JWT_REFRESH_SECRET" 32
check_unsafe_default "VLM_JWT_REFRESH_SECRET"

# Check that secrets are different
if [ ! -z "$VLM_JWT_SECRET" ] && [ ! -z "$VLM_JWT_REFRESH_SECRET" ]; then
    if [ "$VLM_JWT_SECRET" == "$VLM_JWT_REFRESH_SECRET" ]; then
        echo -e "${COLOR_RED}❌ FAIL: VLM_JWT_SECRET and VLM_JWT_REFRESH_SECRET must be different${COLOR_RESET}"
        ((ERRORS++))
    else
        echo -e "${COLOR_GREEN}✅ PASS: JWT secrets are different${COLOR_RESET}"
    fi
fi

echo ""
echo -e "${COLOR_BLUE}📋 Checking Server Mode...${COLOR_RESET}"
echo ""

# Check server mode
if [ -z "$VLM_SERVER_MODE" ]; then
    echo -e "${COLOR_YELLOW}⚠️  WARN: VLM_SERVER_MODE not set (will use default from config)${COLOR_RESET}"
    ((WARNINGS++))
else
    echo -e "${COLOR_GREEN}✅ PASS: VLM_SERVER_MODE is set to '$VLM_SERVER_MODE'${COLOR_RESET}"

    # Production mode checks
    if [ "$VLM_SERVER_MODE" == "release" ]; then
        echo ""
        echo -e "${COLOR_BLUE}📋 Production Mode Checks...${COLOR_RESET}"
        echo ""

        if [ -z "$VLM_WMS_API_KEY" ]; then
            echo -e "${COLOR_RED}❌ FAIL: VLM_WMS_API_KEY is required in production mode${COLOR_RESET}"
            ((ERRORS++))
        else
            echo -e "${COLOR_GREEN}✅ PASS: VLM_WMS_API_KEY is set${COLOR_RESET}"
        fi
    fi
fi

echo ""
echo -e "${COLOR_BLUE}📋 Checking Configuration Files...${COLOR_RESET}"
echo ""

# Check .env file
if [ -f ".env" ]; then
    echo -e "${COLOR_GREEN}✅ PASS: .env file exists${COLOR_RESET}"

    # Check if .env contains unsafe defaults
    if grep -q "dev_secret_key_minimum_32_chars_required_please_change_me" .env 2>/dev/null; then
        echo -e "${COLOR_YELLOW}⚠️  WARN: .env file contains development example secrets${COLOR_RESET}"
        echo -e "${COLOR_YELLOW}   Please generate production secrets using: openssl rand -base64 32${COLOR_RESET}"
        ((WARNINGS++))
    fi
else
    echo -e "${COLOR_YELLOW}⚠️  WARN: .env file not found${COLOR_RESET}"
    echo -e "${COLOR_YELLOW}   Run ./scripts/setup-dev-env.sh to create one${COLOR_RESET}"
    ((WARNINGS++))
fi

# Check .gitignore
if [ -f ".gitignore" ]; then
    if grep -q "^\.env$" .gitignore 2>/dev/null; then
        echo -e "${COLOR_GREEN}✅ PASS: .env is in .gitignore${COLOR_RESET}"
    else
        echo -e "${COLOR_RED}❌ FAIL: .env is NOT in .gitignore${COLOR_RESET}"
        echo -e "${COLOR_RED}   Add '.env' to .gitignore to prevent committing secrets${COLOR_RESET}"
        ((ERRORS++))
    fi
fi

# Check config.yaml for hardcoded secrets
if [ -f "config.yaml" ]; then
    if grep -q "secret:.*['\"].*['\"]" config.yaml 2>/dev/null; then
        if ! grep -q "# ⚠️ SECURITY" config.yaml 2>/dev/null; then
            echo -e "${COLOR_RED}❌ FAIL: config.yaml may contain hardcoded secrets${COLOR_RESET}"
            ((ERRORS++))
        else
            echo -e "${COLOR_GREEN}✅ PASS: config.yaml has security warnings (no hardcoded secrets)${COLOR_RESET}"
        fi
    else
        echo -e "${COLOR_GREEN}✅ PASS: config.yaml contains no hardcoded secrets${COLOR_RESET}"
    fi
fi

echo ""
echo -e "${COLOR_BLUE}📋 Running Security Tests...${COLOR_RESET}"
echo ""

# Run Go security tests
if command -v go &> /dev/null; then
    if go test ./internal/infrastructure/config -run TestJWTSecretValidation -v > /tmp/security_test.log 2>&1; then
        echo -e "${COLOR_GREEN}✅ PASS: JWT secret validation tests passed${COLOR_RESET}"
    else
        echo -e "${COLOR_RED}❌ FAIL: JWT secret validation tests failed${COLOR_RESET}"
        echo -e "${COLOR_RED}   Check /tmp/security_test.log for details${COLOR_RESET}"
        ((ERRORS++))
    fi

    if go test ./internal/infrastructure/config -run TestNoDefaultSecrets -v > /tmp/no_defaults_test.log 2>&1; then
        echo -e "${COLOR_GREEN}✅ PASS: No default secrets test passed${COLOR_RESET}"
    else
        echo -e "${COLOR_RED}❌ FAIL: No default secrets test failed${COLOR_RESET}"
        echo -e "${COLOR_RED}   Check /tmp/no_defaults_test.log for details${COLOR_RESET}"
        ((ERRORS++))
    fi
else
    echo -e "${COLOR_YELLOW}⚠️  WARN: Go not found, skipping security tests${COLOR_RESET}"
    ((WARNINGS++))
fi

# Summary
echo ""
echo -e "${COLOR_BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${COLOR_RESET}"

if [ $ERRORS -eq 0 ] && [ $WARNINGS -eq 0 ]; then
    echo -e "${COLOR_GREEN}✅ All security checks passed!${COLOR_RESET}"
    echo ""
    echo -e "${COLOR_GREEN}🎉 Your configuration is secure and ready for deployment${COLOR_RESET}"
    exit 0
elif [ $ERRORS -eq 0 ]; then
    echo -e "${COLOR_YELLOW}⚠️  Security validation completed with $WARNINGS warning(s)${COLOR_RESET}"
    echo ""
    echo -e "${COLOR_YELLOW}Please review the warnings above and fix them if deploying to production${COLOR_RESET}"
    exit 0
else
    echo -e "${COLOR_RED}❌ Security validation failed with $ERRORS error(s) and $WARNINGS warning(s)${COLOR_RESET}"
    echo ""
    echo -e "${COLOR_RED}Please fix the errors above before deployment${COLOR_RESET}"
    echo ""
    echo -e "${COLOR_BLUE}💡 Quick fixes:${COLOR_RESET}"
    echo "   1. Generate secrets: openssl rand -base64 32"
    echo "   2. Run setup script: ./scripts/setup-dev-env.sh"
    echo "   3. Check documentation: docs/SECURITY_CONFIG.md"
    exit 1
fi
