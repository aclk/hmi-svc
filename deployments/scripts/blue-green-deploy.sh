#!/bin/bash

# VLM HMI 蓝绿部署脚本
# 实现零停机部署，支持自动回滚和健康检查

set -euo pipefail

# =============================================================================
# 配置参数
# =============================================================================

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
PURPLE='\033[0;35m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

# 脚本配置
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
CONFIG_DIR="$SCRIPT_DIR/../config"
LOG_DIR="$SCRIPT_DIR/../logs"
BACKUP_DIR="$SCRIPT_DIR/../backups"

# 部署配置
DEPLOYMENT_NAME="vlm-hmi"
NAMESPACE="vlm-hmi"
DOCKER_REGISTRY="your-registry.com"
IMAGE_TAG="${IMAGE_TAG:-latest}"
HEALTH_CHECK_TIMEOUT="${HEALTH_CHECK_TIMEOUT:-300}"
HEALTH_CHECK_INTERVAL="${HEALTH_CHECK_INTERVAL:-10}"
ROLLBACK_TIMEOUT="${ROLLBACK_TIMEOUT:-600}"

# 环境配置
ENVIRONMENT="${ENVIRONMENT:-production}"
CONFIG_FILE="${CONFIG_DIR}/${ENVIRONMENT}.yaml"
DEPLOYMENT_LOG="$LOG_DIR/deploy-$(date +%Y%m%d-%H%M%S).log"

# Kubernetes配置
KUBECONFIG="${KUBECONFIG:-$HOME/.kube/config}"
CONTEXT="${KUBE_CONTEXT:-default}"

# 颜色输出函数
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1" | tee -a "$DEPLOYMENT_LOG"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1" | tee -a "$DEPLOYMENT_LOG"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1" | tee -a "$DEPLOYMENT_LOG"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1" | tee -a "$DEPLOYMENT_LOG"
}

log_step() {
    echo -e "${PURPLE}[STEP]${NC} $1" | tee -a "$DEPLOYMENT_LOG"
}

# =============================================================================
# 工具函数
# =============================================================================

# 检查依赖
check_dependencies() {
    log_step "检查部署依赖..."

    local deps=("kubectl" "docker" "helm" "jq" "curl")
    local missing_deps=()

    for dep in "${deps[@]}"; do
        if ! command -v "$dep" &> /dev/null; then
            missing_deps+=("$dep")
        fi
    done

    if [ ${#missing_deps[@]} -gt 0 ]; then
        log_error "缺少依赖: ${missing_deps[*]}"
        log_info "请安装缺少的依赖后重试"
        exit 1
    fi

    # 检查kubectl连接
    if ! kubectl cluster-info &> /dev/null; then
        log_error "无法连接到Kubernetes集群"
        exit 1
    fi

    # 检查命名空间
    if ! kubectl get namespace "$NAMESPACE" &> /dev/null; then
        log_warning "命名空间 $NAMESPACE 不存在，将创建"
        kubectl create namespace "$NAMESPACE"
    fi

    log_success "依赖检查完成"
}

# 创建必要目录
create_directories() {
    log_step "创建部署目录..."
    mkdir -p "$LOG_DIR" "$BACKUP_DIR"
    log_success "目录创建完成"
}

# 备份当前部署
backup_current_deployment() {
    log_step "备份当前部署..."

    local backup_file="$BACKUP_DIR/current-deployment-$(date +%Y%m%d-%H%M%S).yaml"

    if kubectl get deployment -n "$NAMESPACE" -l app="$DEPLOYMENT_NAME" -o yaml > "$backup_file" 2>/dev/null; then
        log_success "当前部署已备份到: $backup_file"
        echo "$backup_file"
    else
        log_warning "未找到当前部署，跳过备份"
        echo ""
    fi
}

# 获取当前活跃环境
get_current_environment() {
    local current_env
    current_env=$(kubectl get service -n "$NAMESPACE" -l app="$DEPLOYMENT_NAME" -o jsonpath='{.items[0].spec.selector.app' 2>/dev/null || echo "")

    if [[ -z "$current_env" ]]; then
        # 检查服务标签
        current_env=$(kubectl get service -n "$NAMESPACE" -l app="$DEPLOYMENT_NAME" -o jsonpath='{.items[0].metadata.labels.environment}' 2>/dev/null || echo "")
    fi

    echo "$current_env"
}

# 构建Docker镜像
build_docker_image() {
    log_step "构建Docker镜像..."

    local image_name="${DOCKER_REGISTRY}/${DEPLOYMENT_NAME}:${IMAGE_TAG}"

    # 构建后端镜像
    log_info "构建后端镜像..."
    cd "$PROJECT_ROOT"
    docker build -f deployments/docker/Dockerfile.backend -t "${image_name}-backend" .

    # 构建前端镜像
    log_info "构建前端镜像..."
    cd "$PROJECT_ROOT/../vlm-hmi-modern"
    docker build -f ../go-backend/deployments/docker/Dockerfile.frontend -t "${image_name}-frontend" .

    # 推送镜像
    log_info "推送镜像到仓库..."
    docker push "${image_name}-backend"
    docker push "${image_name}-frontend"

    log_success "镜像构建完成: $image_name"
    echo "$image_name"
}

# 更新Kubernetes配置
update_kubernetes_config() {
    local image_name="$1"
    local target_env="$2"

    log_step "更新Kubernetes配置..."

    # 更新镜像标签
    sed -i "s|image: .*backend:.*|image: ${image_name}-backend|g" "$SCRIPT_DIR/../k8s/deployment.yaml"
    sed -i "s|image: .*frontend:.*|image: ${image_name}-frontend|g" "$SCRIPT_DIR/../k8s/deployment.yaml"

    # 更新环境标签
    sed -i "s|environment: .*|environment: ${target_env}|g" "$SCRIPT_DIR/../k8s/deployment.yaml"

    # 更新部署名称
    sed -i "s|name: ${DEPLOYMENT_NAME}-.*|name: ${DEPLOYMENT_NAME}-${target_env}|g" "$SCRIPT_DIR/../k8s/deployment.yaml"
    sed -i "s|app: ${DEPLOYMENT_NAME}-.*|app: ${DEPLOYMENT_NAME}-${target_env}|g" "$SCRIPT_DIR/../k8s/deployment.yaml"

    log_success "Kubernetes配置已更新"
}

# 部署到目标环境
deploy_to_environment() {
    local target_env="$1"

    log_step "部署到 $target_env 环境..."

    # 应用配置
    kubectl apply -f "$SCRIPT_DIR/../k8s/" --recursive

    # 等待部署完成
    log_info "等待部署完成..."
    kubectl rollout status deployment/"${DEPLOYMENT_NAME}-${target_env}" -n "$NAMESPACE" --timeout=600s

    log_success "$target_env 环境部署完成"
}

# 健康检查
health_check() {
    local deployment_name="$1"
    local service_name="$2"

    log_step "执行健康检查..."

    local start_time=$(date +%s)
    local end_time=$((start_time + HEALTH_CHECK_TIMEOUT))

    while [ $(date +%s) -lt $end_time ]; do
        # 检查Pod状态
        local ready_pods
        ready_pods=$(kubectl get pods -n "$NAMESPACE" -l app="$deployment_name" -o jsonpath='{.items[*].status.containerStatuses[*].ready}' 2>/dev/null || echo "")

        local total_pods
        total_pods=$(kubectl get pods -n "$NAMESPACE" -l app="$deployment_name" -o jsonpath='{.items[*].status.containerStatuses[*].ready}' 2>/dev/null | wc -w || echo "0")

        local ready_count=0
        for status in $ready_pods; do
            if [[ "$status" == "true" ]]; then
                ((ready_count++))
            fi
        done

        log_info "Pod状态: $ready_count/$total_pods 就绪"

        # 检查服务健康端点
        if kubectl get service "$service_name" -n "$NAMESPACE" &>/dev/null; then
            local service_url
            service_url=$(kubectl get service "$service_name" -n "$NAMESPACE" -o jsonpath='{.status.loadBalancer.ingress[0].ip}' 2>/dev/null || echo "")

            if [[ -n "$service_url" ]]; then
                local http_status
                http_status=$(curl -s -o /dev/null -w "%{http_code}" "http://$service_url/health" 2>/dev/null || echo "000")

                if [[ "$http_status" == "200" ]]; then
                    log_success "健康检查通过"
                    return 0
                else
                    log_info "服务健康检查失败: HTTP $http_status"
                fi
            fi
        fi

        # 检查Pod日志中的错误
        local error_logs
        error_logs=$(kubectl logs -n "$NAMESPACE" -l app="$deployment_name" --tail=10 2>/dev/null | grep -i error || true)
        if [[ -n "$error_logs" ]]; then
            log_warning "发现错误日志: $error_logs"
        fi

        sleep $HEALTH_CHECK_INTERVAL
    done

    log_error "健康检查超时"
    return 1
}

# 切换流量
switch_traffic() {
    local new_env="$1"

    log_step "切换流量到 $new_env 环境..."

    # 更新服务选择器
    kubectl patch service "${DEPLOYMENT_NAME}-service" -n "$NAMESPACE" -p '{"spec":{"selector":{"app":"'${DEPLOYMENT_NAME}-${new_env}'"}}}'

    # 等待服务更新
    sleep 10

    # 验证流量切换
    local service_pods
    service_pods=$(kubectl get endpoints "${DEPLOYMENT_NAME}-service" -n "$NAMESPACE" -o jsonpath='{.subsets[*].addresses[*].targetRef.name}' 2>/dev/null || echo "")

    if [[ "$service_pods" == *"${DEPLOYMENT_NAME}-${new_env}"* ]]; then
        log_success "流量切换成功"
    else
        log_error "流量切换失败"
        return 1
    fi
}

# 回滚部署
rollback_deployment() {
    local backup_file="$1"
    local previous_env="$2"

    log_step "执行回滚..."

    if [[ -n "$backup_file" && -f "$backup_file" ]]; then
        log_info "使用备份文件回滚: $backup_file"
        kubectl apply -f "$backup_file"
    elif [[ -n "$previous_env" ]]; then
        log_info "回滚到 $previous_env 环境"
        kubectl patch service "${DEPLOYMENT_NAME}-service" -n "$NAMESPACE" -p '{"spec":{"selector":{"app":"'${DEPLOYMENT_NAME}-${previous_env}'"}}}'
    else
        log_error "无法回滚：缺少备份文件或回滚目标"
        return 1
    fi

    # 等待回滚完成
    kubectl rollout status deployment/"${DEPLOYMENT_NAME}-${previous_env}" -n "$NAMESPACE" --timeout=300s

    log_success "回滚完成"
}

# 清理旧部署
cleanup_old_deployment() {
    local old_env="$1"

    log_step "清理旧部署: $old_env"

    # 检查是否还在使用
    local service_selector
    service_selector=$(kubectl get service "${DEPLOYMENT_NAME}-service" -n "$NAMESPACE" -o jsonpath='{.spec.selector.app}' 2>/dev/null || echo "")

    if [[ "$service_selector" != "${DEPLOYMENT_NAME}-${old_env}" ]]; then
        log_info "删除旧部署: ${DEPLOYMENT_NAME}-${old_env}"
        kubectl delete deployment "${DEPLOYMENT_NAME}-${old_env}" -n "$NAMESPACE" --ignore-not-found=true
        kubectl delete service "${DEPLOYMENT_NAME}-${old_env}-service" -n "$NAMESPACE" --ignore-not-found=true
        log_success "旧部署清理完成"
    else
        log_warning "旧部署仍在使用，跳过清理"
    fi
}

# 生成部署报告
generate_deployment_report() {
    local deployment_env="$1"
    local status="$2"
    local duration="$3"

    log_step "生成部署报告..."

    local report_file="$LOG_DIR/deployment-report-$(date +%Y%m%d-%H%M%S).json"

    local report_data=$(cat <<EOF
{
    "deployment": {
        "name": "$DEPLOYMENT_NAME",
        "environment": "$deployment_env",
        "image_tag": "$IMAGE_TAG",
        "status": "$status",
        "duration_seconds": $duration,
        "timestamp": "$(date -Iseconds)",
        "namespace": "$NAMESPACE"
    },
    "cluster": {
        "context": "$CONTEXT",
        "nodes": $(kubectl get nodes --no-headers | wc -l)
    },
    "pods": {
        "total": $(kubectl get pods -n "$NAMESPACE" -l app="$DEPLOYMENT_NAME-$deployment_env" --no-headers | wc -l),
        "ready": $(kubectl get pods -n "$NAMESPACE" -l app="$DEPLOYMENT_NAME-$deployment_env" --no-headers | awk '{print $2}' | grep -o '[0-9]*/' | grep -o '[0-9]*' | head -1 || echo "0")
    }
}
EOF
)

    echo "$report_data" > "$report_file"
    log_success "部署报告已生成: $report_file"
}

# =============================================================================
# 主要函数
# =============================================================================

# 蓝绿部署主函数
blue_green_deploy() {
    local start_time=$(date +%s)
    local current_env
    local target_env
    local backup_file
    local image_name

    log_info "开始蓝绿部署..."
    log_info "部署名称: $DEPLOYMENT_NAME"
    log_info "命名空间: $NAMESPACE"
    log_info "镜像标签: $IMAGE_TAG"

    # 检查依赖和创建目录
    check_dependencies
    create_directories

    # 备份当前部署
    backup_file=$(backup_current_deployment)

    # 确定当前和目标环境
    current_env=$(get_current_environment)
    if [[ "$current_env" == "blue" ]]; then
        target_env="green"
    else
        target_env="blue"
    fi

    log_info "当前环境: ${current_env:-无}"
    log_info "目标环境: $target_env"

    # 构建镜像
    image_name=$(build_docker_image)

    # 更新配置
    update_kubernetes_config "$image_name" "$target_env"

    # 部署到目标环境
    if ! deploy_to_environment "$target_env"; then
        log_error "部署失败"
        exit 1
    fi

    # 健康检查
    if ! health_check "${DEPLOYMENT_NAME}-${target_env}" "${DEPLOYMENT_NAME}-${target_env}-service"; then
        log_error "健康检查失败，开始回滚..."
        if [[ -n "$backup_file" ]]; then
            rollback_deployment "$backup_file" "$current_env"
        fi
        exit 1
    fi

    # 切换流量
    if ! switch_traffic "$target_env"; then
        log_error "流量切换失败，开始回滚..."
        rollback_deployment "$backup_file" "$current_env"
        exit 1
    fi

    # 最终健康检查
    sleep 30
    if ! health_check "${DEPLOYMENT_NAME}-${target_env}" "${DEPLOYMENT_NAME}-service"; then
        log_error "最终健康检查失败，开始回滚..."
        rollback_deployment "$backup_file" "$current_env"
        exit 1
    fi

    # 清理旧部署
    if [[ -n "$current_env" && "$current_env" != "$target_env" ]]; then
        cleanup_old_deployment "$current_env"
    fi

    # 生成报告
    local end_time=$(date +%s)
    local duration=$((end_time - start_time))
    generate_deployment_report "$target_env" "success" "$duration"

    log_success "蓝绿部署完成！"
    log_success "部署环境: $target_env"
    log_success "部署时长: ${duration}秒"
}

# 显示帮助信息
show_help() {
    cat << EOF
VLM HMI 蓝绿部署脚本

用法: $0 [选项]

选项:
    -h, --help              显示此帮助信息
    -e, --environment ENV   部署环境 (默认: production)
    -t, --tag TAG           镜像标签 (默认: latest)
    -n, --namespace NAMESPACE  Kubernetes命名空间 (默认: vlm-hmi)
    -c, --context CONTEXT    Kubernetes上下文 (默认: default)
    --dry-run              仅显示将要执行的操作
    --rollback              回滚到上一个版本
    --status               显示当前部署状态

环境变量:
    IMAGE_TAG              Docker镜像标签
    ENVIRONMENT            部署环境
    KUBE_CONTEXT           Kubernetes上下文
    HEALTH_CHECK_TIMEOUT    健康检查超时时间 (默认: 300秒)
    ROLLBACK_TIMEOUT        回滚超时时间 (默认: 600秒)

示例:
    $0                           # 部署到生产环境
    $0 -e staging -t v1.2.3     # 部署到测试环境，指定版本
    $0 --rollback                # 回滚到上一个版本
    $0 --status                 # 显示部署状态

EOF
}

# 显示部署状态
show_status() {
    log_step "查询当前部署状态..."

    echo "=== 命名空间: $NAMESPACE ==="
    kubectl get namespace "$NAMESPACE"

    echo ""
    echo "=== 部署信息 ==="
    kubectl get deployment -n "$NAMESPACE" -l app="$DEPLOYMENT_NAME"

    echo ""
    echo "=== 服务信息 ==="
    kubectl get service -n "$NAMESPACE" -l app="$DEPLOYMENT_NAME"

    echo ""
    echo "=== Pod状态 ==="
    kubectl get pods -n "$NAMESPACE" -l app="$DEPLOYMENT_NAME"

    echo ""
    echo "=== 服务端点 ==="
    kubectl get endpoints -n "$NAMESPACE" -l app="$DEPLOYMENT_NAME"
}

# 解析命令行参数
parse_arguments() {
    while [[ $# -gt 0 ]]; do
        case $1 in
            -h|--help)
                show_help
                exit 0
                ;;
            -e|--environment)
                ENVIRONMENT="$2"
                shift 2
                ;;
            -t|--tag)
                IMAGE_TAG="$2"
                shift 2
                ;;
            -n|--namespace)
                NAMESPACE="$2"
                shift 2
                ;;
            -c|--context)
                CONTEXT="$2"
                shift 2
                ;;
            --dry-run)
                DRY_RUN=true
                shift
                ;;
            --rollback)
                ROLLBACK=true
                shift
                ;;
            --status)
                SHOW_STATUS=true
                shift
                ;;
            *)
                log_error "未知参数: $1"
                show_help
                exit 1
                ;;
        esac
    done
}

# =============================================================================
# 主程序入口
# =============================================================================

main() {
    # 解析参数
    parse_arguments "$@"

    # 显示状态
    if [[ "${SHOW_STATUS:-false}" == "true" ]]; then
        show_status
        exit 0
    fi

    # 回滚操作
    if [[ "${ROLLBACK:-false}" == "true" ]]; then
        log_step "执行回滚操作..."
        local current_env
        current_env=$(get_current_environment)

        if [[ -n "$current_env" ]]; then
            local previous_env="blue"
            if [[ "$current_env" == "blue" ]]; then
                previous_env="green"
            fi
            rollback_deployment "" "$previous_env"
        else
            log_error "未找到当前部署状态"
            exit 1
        fi
        exit 0
    fi

    # 干运行模式
    if [[ "${DRY_RUN:-false}" == "true" ]]; then
        log_info "干运行模式 - 不会执行实际部署"
        log_info "当前环境: $(get_current_environment)"
        log_info "目标环境: blue/green (自动选择)"
        log_info "镜像标签: $IMAGE_TAG"
        log_info "命名空间: $NAMESPACE"
        exit 0
    fi

    # 执行蓝绿部署
    blue_green_deploy
}

# 脚本入口
if [[ "${BASH_SOURCE[0]}" == "${0}" ]]; then
    main "$@"
fi