#!/bin/bash

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
PROJECT_ID=${PROJECT_ID:-"gitartha-engine"}
REGION=${REGION:-"us-central1"}
DB_INSTANCE=${DB_INSTANCE:-"gitartha-db"}
DB_NAME=${DB_NAME:-"gitartha"}
DB_USER=${DB_USER:-"gitartha-user"}
DB_PASSWORD=${DB_PASSWORD:-$(openssl rand -base64 32)}

echo -e "${BLUE}🚀 Gitartha Engine Deployment Script${NC}"
echo -e "${BLUE}=====================================${NC}"

# Function to check if command exists
command_exists() {
    command -v "$1" >/dev/null 2>&1
}

# Check prerequisites
check_prerequisites() {
    echo -e "${YELLOW}📋 Checking prerequisites...${NC}"

    if ! command_exists gcloud; then
        echo -e "${RED}❌ gcloud CLI is not installed. Please install Google Cloud CLI.${NC}"
        exit 1
    fi

    if ! command_exists docker; then
        echo -e "${RED}❌ Docker is not installed. Please install Docker.${NC}"
        exit 1
    fi

    echo -e "${GREEN}✅ Prerequisites check passed.${NC}"
}

# Set up Google Cloud project
setup_gcp() {
    echo -e "${YELLOW}🔧 Setting up Google Cloud project...${NC}"

    # Set project
    gcloud config set project $PROJECT_ID

    # Enable required APIs
    echo -e "${BLUE}Enabling required Google Cloud APIs...${NC}"
    gcloud services enable cloudbuild.googleapis.com
    gcloud services enable run.googleapis.com
    gcloud services enable sqladmin.googleapis.com
    gcloud services enable secretmanager.googleapis.com
    gcloud services enable containerregistry.googleapis.com

    # Enable Cloud Build for automated builds
    gcloud services enable cloudbuild.googleapis.com

    echo -e "${GREEN}✅ Google Cloud setup completed.${NC}"
}

# Create Cloud SQL instance
create_cloud_sql() {
    echo -e "${YELLOW}🗄️ Creating Cloud SQL instance...${NC}"

    # Create PostgreSQL instance with pgvector
    gcloud sql instances create $DB_INSTANCE \
        --database-version=POSTGRES_14 \
        --tier=db-f1-micro \
        --region=$REGION \
        --root-password=$DB_PASSWORD \
        --assign-ip

    # Wait for instance to be ready
    echo -e "${BLUE}Waiting for Cloud SQL instance to be ready...${NC}"
    sleep 30

    # Create database
    gcloud sql databases create $DB_NAME --instance=$DB_INSTANCE

    # Create database user
    gcloud sql users create $DB_USER \
        --instance=$DB_INSTANCE \
        --password=$DB_PASSWORD

    echo -e "${GREEN}✅ Cloud SQL instance created.${NC}"
    echo -e "${BLUE}📝 Database connection details:${NC}"
    echo -e "  Instance: $DB_INSTANCE"
    echo -e "  Database: $DB_NAME"
    echo -e "  User: $DB_USER"
    echo -e "  Password: [HIDDEN]"
}

# Build and push Docker images
build_and_push_images() {
    echo -e "${YELLOW}🐳 Building and pushing Docker images...${NC}"

    # Configure Docker to use gcloud as a credential helper
    gcloud auth configure-docker --quiet

    # Build and push API image
    docker build -f Dockerfile.api -t gcr.io/$PROJECT_ID/gitartha-api:latest .
    docker push gcr.io/$PROJECT_ID/gitartha-api:latest

    # Build and push ML service image
    docker build -f Dockerfile.ml -t gcr.io/$PROJECT_ID/gitartha-ml:latest .
    docker push gcr.io/$PROJECT_ID/gitartha-ml:latest

    echo -e "${GREEN}✅ Docker images built and pushed.${NC}"
}

# Deploy to Cloud Run
deploy_to_cloud_run() {
    echo -e "${YELLOW}🚀 Deploying to Cloud Run...${NC}"

    # Get Cloud SQL instance IP
    DB_IP=$(gcloud sql instances describe $DB_INSTANCE --format="value(ipAddresses[0].ipAddress)")

    # Create database connection string
    DATABASE_URL="postgres://$DB_USER:$DB_PASSWORD@$DB_IP:5432/$DB_NAME?sslmode=require"

    # Deploy ML service first (API depends on it)
    echo -e "${BLUE}Deploying ML service...${NC}"
    gcloud run deploy gitartha-ml \
        --image gcr.io/$PROJECT_ID/gitartha-ml:latest \
        --platform managed \
        --region $REGION \
        --allow-unauthenticated \
        --port 5001 \
        --memory 1Gi \
        --cpu 1 \
        --max-instances 3 \
        --set-env-vars "DATABASE_URL=$DATABASE_URL"

    # Get ML service URL
    ML_SERVICE_URL=$(gcloud run services describe gitartha-ml --region=$REGION --format="value(status.url)")

    # Deploy API service
    echo -e "${BLUE}Deploying API service...${NC}"
    gcloud run deploy gitartha-api \
        --image gcr.io/$PROJECT_ID/gitartha-api:latest \
        --platform managed \
        --region $REGION \
        --allow-unauthenticated \
        --port 8080 \
        --memory 512Mi \
        --cpu 1 \
        --max-instances 10 \
        --set-env-vars "DATABASE_URL=$DATABASE_URL,ML_SERVICE_URL=$ML_SERVICE_URL,PORT=8080,ENV=production"

    echo -e "${GREEN}✅ Services deployed to Cloud Run.${NC}"
}

# Run database migrations
run_migrations() {
    echo -e "${YELLOW}🗄️ Running database migrations...${NC}"

    # Get Cloud SQL instance IP
    DB_IP=$(gcloud sql instances describe $DB_INSTANCE --format="value(ipAddresses[0].ipAddress)")

    # Create a temporary container to run migrations
    MIGRATION_IMAGE="gcr.io/$PROJECT_ID/gitartha-migrations:latest"

    # Build migration image
    cat > Dockerfile.migrations << EOF
FROM golang:1.23-alpine AS builder
RUN apk add --no-cache git
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o migrate ./cmd/api

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/migrate .
COPY migrations ./migrations
CMD ["./migrate"]
EOF

    docker build -f Dockerfile.migrations -t $MIGRATION_IMAGE .
    docker push $MIGRATION_IMAGE

    # Run migrations (this would need to be done manually or through a job)
    echo -e "${YELLOW}⚠️  Database migrations need to be run manually:${NC}"
    echo -e "   DATABASE_URL=\"$DATABASE_URL\" make migrate-up"

    echo -e "${GREEN}✅ Migration setup completed.${NC}"
}

# Main deployment function
main() {
    check_prerequisites
    setup_gcp
    create_cloud_sql
    build_and_push_images
    deploy_to_cloud_run
    run_migrations

    # Get API URL
    API_URL=$(gcloud run services describe gitartha-api --region=$REGION --format="value(status.url)")

    echo -e "${GREEN}🎉 Deployment completed successfully!${NC}"
    echo -e "${BLUE}📍 API URL: $API_URL${NC}"
    echo -e "${BLUE}📍 ML Service URL: $ML_SERVICE_URL${NC}"
    echo -e "${YELLOW}🔧 Next steps:${NC}"
    echo -e "   1. Run database migrations: DATABASE_URL=\"$DATABASE_URL\" make migrate-up"
    echo -e "   2. Load initial data: go run ./cmd/ingest --csv bg.csv"
    echo -e "   3. Generate embeddings: cd scripts && python generate_embeddings_pgvector.py"
    echo -e "   4. Deploy frontend to Vercel"
}

# Handle script arguments
case "${1:-deploy}" in
    "deploy")
        main
        ;;
    "cleanup")
        echo -e "${YELLOW}🧹 Cleaning up resources...${NC}"
        gcloud run services delete gitartha-api --region=$REGION --quiet || true
        gcloud run services delete gitartha-ml --region=$REGION --quiet || true
        gcloud sql instances delete $DB_INSTANCE --quiet || true
        echo -e "${GREEN}✅ Cleanup completed.${NC}"
        ;;
    *)
        echo -e "${RED}❌ Unknown command: $1${NC}"
        echo -e "Usage: $0 [deploy|cleanup]"
        exit 1
        ;;
esac
