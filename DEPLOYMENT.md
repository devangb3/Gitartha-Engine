# 🚀 Gitartha Engine Deployment Guide

This guide covers the complete deployment of Gitartha Engine to Google Cloud Platform and Vercel.

## 📋 Architecture Overview

```
┌─────────────────┐    ┌─────────────────┐
│   Vercel        │    │  Google Cloud   │
│   (Frontend)    │◄──►│   Cloud Run     │
│                 │    │   (Backend)     │
└─────────────────┘    └─────────────────┘
                              │
                              ▼
                       ┌─────────────────┐
                       │  Cloud SQL      │
                       │  (PostgreSQL)   │
                       └─────────────────┘
                              │
                              ▼
                       ┌─────────────────┐
                       │  Cloud Run      │
                       │  (ML Service)   │
                       └─────────────────┘
```

## 🛠️ Prerequisites

1. **Google Cloud Account** with billing enabled
2. **Vercel Account** for frontend deployment
3. **Docker** installed locally
4. **Google Cloud CLI** (`gcloud`) installed and authenticated
5. **Git** repository access

## 🚀 Quick Deployment

### 1. One-Click Deployment Script

```bash
# Set your project configuration
export PROJECT_ID="your-gcp-project"
export REGION="us-central1"

# Run the deployment script
chmod +x deploy.sh
./deploy.sh deploy
```

### 2. Manual Deployment Steps

#### A. Google Cloud Setup

**Create Google Cloud Project:**
```bash
# Create new project (skip if already exists)
gcloud projects create gitartha-engine --name="Gitartha Engine"

# Set project
gcloud config set project gitartha-engine

# Enable required APIs
gcloud services enable cloudbuild.googleapis.com
gcloud services enable run.googleapis.com
gcloud services enable sqladmin.googleapis.com
gcloud services enable secretmanager.googleapis.com
gcloud services enable containerregistry.googleapis.com
```

**Create Cloud SQL Database:**
```bash
# Create PostgreSQL instance
gcloud sql instances create gitartha-db \
    --database-version=POSTGRES_14 \
    --tier=db-f1-micro \
    --region=us-central1 \
    --root-password=$(openssl rand -base64 32)

# Create database
gcloud sql databases create gitartha --instance=gitartha-db

# Create database user
gcloud sql users create gitartha-user \
    --instance=gitartha-db \
    --password=$(openssl rand -base64 32)
```

#### B. Build and Deploy Backend Services

**Build Docker Images:**
```bash
# Configure Docker for GCP
gcloud auth configure-docker --quiet

# Build and push API image
docker build -f Dockerfile.api -t gcr.io/$PROJECT_ID/gitartha-api:latest .
docker push gcr.io/$PROJECT_ID/gitartha-api:latest

# Build and push ML service image
docker build -f Dockerfile.ml -t gcr.io/$PROJECT_ID/gitartha-ml:latest .
docker push gcr.io/$PROJECT_ID/gitartha-ml:latest
```

**Deploy to Cloud Run:**
```bash
# Get database connection details
DB_IP=$(gcloud sql instances describe gitartha-db --format="value(ipAddresses[0].ipAddress)")
DB_PASSWORD=$(gcloud sql users describe gitartha-user --instance=gitartha-db --format="value(password)")

# Deploy ML service first
gcloud run deploy gitartha-ml \
    --image gcr.io/$PROJECT_ID/gitartha-ml:latest \
    --platform managed \
    --region us-central1 \
    --allow-unauthenticated \
    --port 5001 \
    --memory 1Gi \
    --cpu 1 \
    --max-instances 3 \
    --set-env-vars "DATABASE_URL=postgres://gitartha-user:$DB_PASSWORD@$DB_IP:5432/gitartha?sslmode=require"

# Deploy API service
ML_SERVICE_URL=$(gcloud run services describe gitartha-ml --region=us-central1 --format="value(status.url)")

gcloud run deploy gitartha-api \
    --image gcr.io/$PROJECT_ID/gitartha-api:latest \
    --platform managed \
    --region us-central1 \
    --allow-unauthenticated \
    --port 8080 \
    --memory 512Mi \
    --cpu 1 \
    --max-instances 10 \
    --set-env-vars "DATABASE_URL=postgres://gitartha-user:$DB_PASSWORD@$DB_IP:5432/gitartha?sslmode=require,ML_SERVICE_URL=$ML_SERVICE_URL,PORT=8080,ENV=production"
```

#### C. Initialize Database

**Run Database Migrations:**
```bash
# Set database URL
export DATABASE_URL="postgres://gitartha-user:$DB_PASSWORD@$DB_IP:5432/gitartha?sslmode=require"

# Run migrations
make migrate-up

# Load initial data
go run ./cmd/ingest --csv bg.csv

# Generate embeddings
cd scripts
python generate_embeddings_pgvector.py
```

#### D. Deploy Frontend to Vercel

**Install Vercel CLI:**
```bash
npm i -g vercel
```

**Deploy Frontend:**
```bash
cd frontend

# Login to Vercel
vercel login

# Deploy (first time)
vercel --prod

# Or link existing project
vercel link
vercel --prod
```

**Configure Vercel Rewrites:**
Update `vercel.json` with your actual API URL:
```json
{
  "rewrites": [
    {
      "source": "/api/(.*)",
      "destination": "https://your-api-url.run.app/api/$1"
    }
  ]
}
```

## ⚙️ Configuration Management

### Environment Variables

**Backend (Cloud Run):**
```bash
DATABASE_URL=postgres://gitartha-user:PASSWORD@IP:5432/gitartha?sslmode=require
ML_SERVICE_URL=https://gitartha-ml-xyz.run.app
PORT=8080
ENV=production
LOG_LEVEL=info
```

**ML Service (Cloud Run):**
```bash
DATABASE_URL=postgres://gitartha-user:PASSWORD@IP:5432/gitartha?sslmode=require
```

**Frontend (Vercel):**
```bash
NEXT_PUBLIC_API_URL=https://your-api-url.run.app
```

### Secrets Management

Use Google Cloud Secret Manager for sensitive data:

```bash
# Create secrets
echo -n "your-db-password" | gcloud secrets create db-password --data-file=-
echo -n "your-jwt-secret" | gcloud secrets create jwt-secret --data-file=-

# Grant access to Cloud Run services
gcloud secrets add-iam-policy-binding db-password \
    --member="serviceAccount:$(gcloud run services describe gitartha-api --region=us-central1 --format='value(spec.template.spec.serviceAccountName')" \
    --role="roles/secretmanager.secretAccessor"

# Use in Cloud Run environment variables
--set-env-vars "DB_PASSWORD=$(gcloud secrets versions access latest --secret=db-password)"
```

## 🔍 Monitoring and Logging

### Cloud Monitoring Setup

```bash
# Enable monitoring APIs
gcloud services enable monitoring.googleapis.com
gcloud services enable logging.googleapis.com

# Create uptime checks
gcloud monitoring uptime-checks create gitartha-api \
    --display-name="Gitartha API Uptime Check" \
    --http-check-path="/healthz" \
    --http-check-port=8080

# Set up alerting policies
gcloud alpha monitoring policies create \
    --display-name="High CPU Usage" \
    --condition-filter="metric.type=\"run.googleapis.com/container/cpu/utilization\" AND resource.type=\"cloud_run_revision\"" \
    --condition-threshold-value=0.8 \
    --condition-threshold-duration=300s
```

### Custom Dashboards

Access Cloud Console → Monitoring → Dashboards to create custom dashboards for:
- API response times
- Error rates
- Database connections
- ML service health

## 🚀 Scaling and Performance

### Cloud Run Configuration

**API Service:**
- **Memory**: 512Mi - 2Gi (based on load)
- **CPU**: 1 - 4 cores (based on concurrent requests)
- **Max instances**: 10-100 (based on expected traffic)
- **Concurrency**: 80-1000 (requests per instance)

**ML Service:**
- **Memory**: 1Gi - 4Gi (for model loading)
- **CPU**: 1 - 2 cores (for embedding generation)
- **Max instances**: 3-10 (based on search load)
- **Concurrency**: 10-50 (lower due to ML processing)

### Database Optimization

```bash
# Enable read replicas for high read load
gcloud sql instances patch gitartha-db \
    --read-replicas=db-replica-1

# Configure connection pooling
# Update your application to use pgx/v5 with connection pooling
```

## 🔒 Security Best Practices

### Network Security

```bash
# Configure VPC for services
gcloud compute networks create gitartha-network --subnet-mode=auto

# Create serverless VPC connector
gcloud compute networks vpc-access connectors create gitartha-connector \
    --network gitartha-network \
    --region us-central1 \
    --range 10.8.0.0/28

# Update Cloud Run services to use VPC
gcloud run services update gitartha-api \
    --vpc-connector gitartha-connector \
    --vpc-egress private-ranges-only
```

### Authentication

```bash
# Set up IAP (Identity-Aware Proxy) for admin access
gcloud compute backend-services create gitartha-backend \
    --global

# Configure OAuth consent screen
gcloud alpha iap oauth-brands create \
    --application_title="Gitartha Engine" \
    --support_email=your-email@example.com
```

### SSL/TLS

Cloud Run and Cloud SQL automatically provide SSL certificates. Ensure your application uses HTTPS endpoints.

## 🔄 CI/CD Pipeline

### GitHub Actions Workflow

Create `.github/workflows/deploy.yml`:

```yaml
name: Deploy to Production

on:
  push:
    branches: [ main ]

jobs:
  deploy:
    runs-on: ubuntu-latest

    steps:
    - uses: actions/checkout@v3

    - name: Set up Cloud SDK
      uses: google-github-actions/setup-gcloud@v1
      with:
        project_id: ${{ secrets.GCP_PROJECT_ID }}

    - name: Configure Docker
      run: gcloud auth configure-docker --quiet

    - name: Build and Deploy API
      run: |
        docker build -f Dockerfile.api -t gcr.io/$PROJECT_ID/gitartha-api:$GITHUB_SHA .
        docker push gcr.io/$PROJECT_ID/gitartha-api:$GITHUB_SHA
        gcloud run deploy gitartha-api --image gcr.io/$PROJECT_ID/gitartha-api:$GITHUB_SHA --region us-central1

    - name: Deploy Frontend
      uses: amondnet/vercel-action@v25
      with:
        vercel-token: ${{ secrets.VERCEL_TOKEN }}
        github-token: ${{ secrets.GITHUB_TOKEN }}
        vercel-org-id: ${{ secrets.VERCEL_ORG_ID }}
        vercel-project-id: ${{ secrets.VERCEL_PROJECT_ID }}
        working-directory: ./frontend
```

## 📊 Cost Optimization

### Cloud Run
- Use appropriate memory/CPU allocations
- Set concurrency limits to maximize instance utilization
- Enable cold start optimization with minimum instances > 0

### Cloud SQL
- Start with `db-f1-micro` for development
- Use read replicas for read-heavy workloads
- Enable automatic storage increase
- Monitor and optimize query performance

### Monitoring Costs
- Set appropriate retention periods for logs
- Use sampling for high-volume metrics
- Create custom metrics only when necessary

## 🔧 Troubleshooting

### Common Issues

**Database Connection Issues:**
```bash
# Check Cloud SQL instance status
gcloud sql instances describe gitartha-db

# Test database connectivity
gcloud sql connect gitartha-db --user=gitartha-user
```

**Cloud Run Service Issues:**
```bash
# Check service logs
gcloud run services logs read gitartha-api --region=us-central1

# Get service status
gcloud run services describe gitartha-api --region=us-central1
```

**Vercel Deployment Issues:**
```bash
# Check build logs
vercel logs --follow

# Redeploy
vercel --prod --force
```

## 📞 Support and Maintenance

### Regular Tasks

1. **Weekly**: Review Cloud Run metrics and costs
2. **Monthly**: Update dependencies and security patches
3. **Quarterly**: Performance testing and optimization review

### Backup Strategy

```bash
# Enable automated backups for Cloud SQL
gcloud sql instances patch gitartha-db \
    --backup-start-time=02:00

# Create manual backup before major updates
gcloud sql backups create --instance=gitartha-db
```

### Rollback Strategy

```bash
# Rollback Cloud Run service
gcloud run services update-traffic gitartha-api \
    --region=us-central1 \
    --to-revisions gitartha-api-00001-abc=100

# Restore database from backup
gcloud sql backups restore gitartha-backup-id --restore-instance=gitartha-restore
```

## 🎯 Next Steps

1. **Set up domain and SSL certificates**
2. **Configure CDN (Cloud CDN or Cloudflare)**
3. **Implement rate limiting and API quotas**
4. **Set up comprehensive monitoring dashboards**
5. **Configure automated security scanning**
6. **Implement database connection pooling**
7. **Add API versioning strategy**

---

For questions or issues, refer to the troubleshooting section or open an issue in the project repository.
