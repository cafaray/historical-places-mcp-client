#!/bin/bash

set -euo pipefail

# Script configuration
readonly SCRIPT_NAME="$(basename "$0")"
readonly APP_NAME="historical-places-mcp-client"
readonly DEFAULT_VERSION="latest"
readonly DEFAULT_PORT="8081"

# Color codes for output
readonly RED='\033[0;31m'
readonly GREEN='\033[0;32m'
readonly YELLOW='\033[1;33m'
readonly BLUE='\033[0;34m'
readonly NC='\033[0m' # No Color

# Logging functions
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1" >&2
}

# Usage function
usage() {
    cat << EOF
Usage: $SCRIPT_NAME [OPTIONS]

Deploy Historical Places MCP Client locally using Docker

OPTIONS:
    -v, --version VERSION    Docker image version (default: $DEFAULT_VERSION)
    -b, --build             Build the application before deployment
    -d, --deploy            Deploy the container locally
    -p, --port PORT         Local port to expose (default: $DEFAULT_PORT)
    -m, --mode MODE         Run mode: 'mcp' or 'http' (default: http)
    -u, --upstream URL      Upstream service URL (default: http://localhost:8080)
    -h, --help              Show this help message

EXAMPLES:
    $SCRIPT_NAME --build --deploy --version v1.0.0
    $SCRIPT_NAME -bd -v latest -p 8081 -m http
    $SCRIPT_NAME -bd -v latest -m mcp -u http://host.docker.internal:8080

EOF
}

# Validation functions
validate_docker() {
    if ! command -v docker &> /dev/null; then
        log_error "Docker is not installed or not in PATH"
        exit 1
    fi
    
    if ! docker info &> /dev/null; then
        log_error "Docker daemon is not running"
        exit 1
    fi
}

validate_version() {
    local version="$1"
    if [[ ! "$version" =~ ^[a-zA-Z0-9._-]+$ ]]; then
        log_error "Invalid version format: $version"
        exit 1
    fi
}

validate_port() {
    local port="$1"
    if [[ ! "$port" =~ ^[0-9]+$ ]] || [ "$port" -lt 1 ] || [ "$port" -gt 65535 ]; then
        log_error "Invalid port number: $port"
        exit 1
    fi
}

validate_mode() {
    local mode="$1"
    if [[ "$mode" != "mcp" && "$mode" != "http" ]]; then
        log_error "Invalid mode: $mode. Must be 'mcp' or 'http'"
        exit 1
    fi
}

# Build function
build_image() {
    local version="$1"
    local start_time build_time
    
    log_info "Building Docker image for ARM64 architecture..."
    start_time=$(date +%s)
    
    if docker build --platform linux/arm64 -t "$APP_NAME:$version" .; then
        build_time=$(($(date +%s) - start_time))
        log_success "Image built successfully in ${build_time}s"
        return 0
    else
        log_error "Failed to build Docker image"
        return 1
    fi
}

# Deploy function
deploy_local() {
    local version="$1"
    local port="$2"
    local mode="$3"
    local upstream="$4"
    local start_time deploy_time
    
    log_info "Stopping existing container if running..."
    docker stop "$APP_NAME" 2>/dev/null || true
    docker rm "$APP_NAME" 2>/dev/null || true
    
    log_info "Deploying container locally on port $port in $mode mode..."
    start_time=$(date +%s)
    
    local docker_cmd=(
        docker run -d
        --name "$APP_NAME"
        --platform linux/arm64
        -p "$port:8081"
        -e "HISTORICAL_PLACES_BASE_URL=$upstream"
        --restart unless-stopped
    )
    
    # Add mode-specific arguments
    if [[ "$mode" == "mcp" ]]; then
        docker_cmd+=(-i "$APP_NAME:$version" ./main -mode=mcp)
    else
        docker_cmd+=("$APP_NAME:$version" ./main -mode=http -port=8081)
    fi
    
    if "${docker_cmd[@]}"; then
        deploy_time=$(($(date +%s) - start_time))
        log_success "Container deployed successfully in ${deploy_time}s"
        
        if [[ "$mode" == "http" ]]; then
            log_info "Application available at: http://localhost:$port"
            log_info "Health check: http://localhost:$port/health"
            log_info "API endpoint: http://localhost:$port/api/mcp-client/search"
        else
            log_info "MCP server running in interactive mode"
            log_info "Connect via stdin/stdout for MCP protocol communication"
        fi
        return 0
    else
        log_error "Failed to deploy container"
        return 1
    fi
}

# Main function
main() {
    local version="$DEFAULT_VERSION"
    local port="$DEFAULT_PORT"
    local mode="http"
    local upstream="http://localhost:8080"
    local build_flag=false
    local deploy_flag=false
    local total_start_time
    
    # Parse arguments
    while [[ $# -gt 0 ]]; do
        case $1 in
            -v|--version)
                version="$2"
                shift 2
                ;;
            -b|--build)
                build_flag=true
                shift
                ;;
            -d|--deploy)
                deploy_flag=true
                shift
                ;;
            -p|--port)
                port="$2"
                shift 2
                ;;
            -m|--mode)
                mode="$2"
                shift 2
                ;;
            -u|--upstream)
                upstream="$2"
                shift 2
                ;;
            -h|--help)
                usage
                exit 0
                ;;
            *)
                log_error "Unknown option: $1"
                usage
                exit 1
                ;;
        esac
    done
    
    # Validate inputs
    validate_version "$version"
    validate_port "$port"
    validate_mode "$mode"
    validate_docker
    
    # Check if at least one action is specified
    if [[ "$build_flag" == false && "$deploy_flag" == false ]]; then
        log_error "At least one action (--build or --deploy) must be specified"
        usage
        exit 1
    fi
    
    total_start_time=$(date +%s)
    log_info "Starting local deployment process..."
    log_info "Version: $version, Port: $port, Mode: $mode, Upstream: $upstream"
    
    # Execute actions
    if [[ "$build_flag" == true ]]; then
        build_image "$version" || exit 1
    fi
    
    if [[ "$deploy_flag" == true ]]; then
        # Check if image exists
        if ! docker image inspect "$APP_NAME:$version" &> /dev/null; then
            log_error "Image $APP_NAME:$version not found. Run with --build first."
            exit 1
        fi
        deploy_local "$version" "$port" "$mode" "$upstream" || exit 1
    fi
    
    local total_time=$(($(date +%s) - total_start_time))
    log_success "Local deployment completed in ${total_time}s"
}

# Run main function with all arguments
main "$@"