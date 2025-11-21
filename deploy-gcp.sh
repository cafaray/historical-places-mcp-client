#!/bin/bash

set -euo pipefail

# Script configuration
readonly SCRIPT_NAME="$(basename "$0")"
readonly APP_NAME="historical-places-mcp-client"
readonly DEFAULT_VERSION="latest"
readonly GCP_REGION="europe-southwest1"
readonly DEFAULT_PROJECT_ID=""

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

Deploy Historical Places MCP Client to Google Cloud Run

OPTIONS:
    -v, --version VERSION       Docker image version (default: $DEFAULT_VERSION)
    -p, --project PROJECT_ID    GCP Project ID (required)
    -b, --build                Build and push the image to GCR
    -d, --deploy               Deploy to Cloud Run
    -m, --mode MODE            Run mode: 'http' only (MCP mode not supported in Cloud Run)
    -u, --upstream URL         Upstream service URL (required for deployment)
    -h, --help                 Show this help message

ENVIRONMENT VARIABLES:
    HISTORICAL_PLACES_BASE_URL  Base URL of the historical places service

EXAMPLES:
    $SCRIPT_NAME --build --deploy --version v1.0.0 --project my-gcp-project --upstream https://my-service.run.app
    $SCRIPT_NAME -bd -v latest -p my-project -u https://historical-places.run.app

EOF
}

# Validation functions
validate_gcloud() {
    if ! command -v gcloud &> /dev/null; then
        log_error "gcloud CLI is not installed or not in PATH"
        exit 1
    fi
    
    if ! gcloud auth list --filter=status:ACTIVE --format="value(account)" | head -n1 &> /dev/null; then
        log_error "Not authenticated with gcloud. Run 'gcloud auth login'"
        exit 1
    fi
}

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

validate_project() {
    local project_id="$1"
    if [[ -z "$project_id" ]]; then
        log_error "Project ID is required"
        exit 1
    fi
    
    if ! gcloud projects describe "$project_id" &> /dev/null; then
        log_error "Project '$project_id' not found or no access"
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

validate_mode() {
    local mode="$1"
    if [[ "$mode" != "http" ]]; then
        log_error "Only 'http' mode is supported for Cloud Run deployment"
        exit 1
    fi
}

validate_apis() {
    local project_id="$1"
    local required_apis=("run.googleapis.com" "containerregistry.googleapis.com")
    
    log_info "Checking required APIs..."
    for api in "${required_apis[@]}"; do
        if ! gcloud services list --enabled --project="$project_id" --filter="name:$api" --format="value(name)" | grep -q "$api"; then
            log_warning "API $api is not enabled. Enabling..."
            gcloud services enable "$api" --project="$project_id"
        fi
    done
}

# Build and push function
build_and_push() {
    local version="$1"
    local project_id="$2"
    local image_url="gcr.io/$project_id/$APP_NAME:$version"
    local start_time build_time push_time
    
    log_info "Configuring Docker for GCR..."
    gcloud auth configure-docker --quiet
    
    log_info "Building Docker image for AMD64..."
    start_time=$(date +%s)
    
    if docker build --platform linux/amd64 -t "$image_url" .; then
        build_time=$(($(date +%s) - start_time))
        log_success "Image built successfully in ${build_time}s"
    else
        log_error "Failed to build Docker image"
        return 1
    fi
    
    log_info "Pushing image to GCR..."
    start_time=$(date +%s)
    
    if docker push "$image_url"; then
        push_time=$(($(date +%s) - start_time))
        log_success "Image pushed successfully in ${push_time}s"
        echo "$image_url"
        return 0
    else
        log_error "Failed to push image to GCR"
        return 1
    fi
}

# Deploy function
deploy_cloud_run() {
    local version="$1"
    local project_id="$2"
    local upstream="$3"
    local image_url="gcr.io/$project_id/$APP_NAME:$version"
    local start_time deploy_time service_url
    
    log_info "Deploying to Cloud Run..."
    start_time=$(date +%s)
    
    local deploy_cmd=(
        gcloud run deploy "$APP_NAME"
        --image="$image_url"
        --platform=managed
        --region="$GCP_REGION"
        --project="$project_id"
        --allow-unauthenticated
        --port=8081
        --memory=512Mi
        --cpu=1
        --min-instances=0
        --max-instances=10
        --timeout=300
        --concurrency=100
        --set-env-vars="HISTORICAL_PLACES_BASE_URL=$upstream"
        --args="./main,-mode=http,-port=8081"
    )
    
    if "${deploy_cmd[@]}" --format="value(status.url)" > /tmp/service_url.txt; then
        deploy_time=$(($(date +%s) - start_time))
        service_url=$(cat /tmp/service_url.txt)
        rm -f /tmp/service_url.txt
        
        log_success "Service deployed successfully in ${deploy_time}s"
        log_info "Service URL: $service_url"
        log_info "Health check: $service_url/health"
        log_info "API endpoint: $service_url/api/mcp-client/search"
        return 0
    else
        log_error "Failed to deploy to Cloud Run"
        return 1
    fi
}

# Main function
main() {
    local version="$DEFAULT_VERSION"
    local project_id="$DEFAULT_PROJECT_ID"
    local mode="http"
    local upstream=""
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
            -p|--project)
                project_id="$2"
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
    validate_project "$project_id"
    validate_mode "$mode"
    validate_gcloud
    validate_docker
    
    # Check if at least one action is specified
    if [[ "$build_flag" == false && "$deploy_flag" == false ]]; then
        log_error "At least one action (--build or --deploy) must be specified"
        usage
        exit 1
    fi
    
    # Validate upstream URL for deployment
    if [[ "$deploy_flag" == true && -z "$upstream" ]]; then
        log_error "Upstream URL is required for deployment. Use --upstream option."
        exit 1
    fi
    
    validate_apis "$project_id"
    
    total_start_time=$(date +%s)
    log_info "Starting GCP deployment process..."
    log_info "Project: $project_id, Version: $version, Region: $GCP_REGION"
    log_info "Mode: $mode, Upstream: $upstream"
    
    # Execute actions
    local image_url=""
    if [[ "$build_flag" == true ]]; then
        image_url=$(build_and_push "$version" "$project_id") || exit 1
    fi
    
    if [[ "$deploy_flag" == true ]]; then
        # Check if image exists in GCR
        if [[ -z "$image_url" ]]; then
            image_url="gcr.io/$project_id/$APP_NAME:$version"
            if ! gcloud container images describe "$image_url" --project="$project_id" &> /dev/null; then
                log_error "Image $image_url not found in GCR. Run with --build first."
                exit 1
            fi
        fi
        deploy_cloud_run "$version" "$project_id" "$upstream" || exit 1
    fi
    
    local total_time=$(($(date +%s) - total_start_time))
    log_success "GCP deployment completed in ${total_time}s"
}

# Run main function with all arguments
main "$@"