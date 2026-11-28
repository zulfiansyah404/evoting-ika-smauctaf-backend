pipeline {
    agent any

    environment {
        // Proxy resmi modul Go untuk tahap verifikasi & unit test
        GOPROXY = 'https://proxy.golang.org,direct'

        // Direktori deployment di server (tempat .env, seeds/, dan docker-compose.yml berada)
        DEPLOY_DIR = '/opt/evoting-ika-smauctaf-backend'

        // Nama Docker image untuk API & Worker
        API_IMAGE_NAME = 'evoting-ika-smauctaf-api'
        WORKER_IMAGE_NAME = 'evoting-ika-smauctaf-worker'

        // Aktifkan Docker BuildKit agar build multi-stage lebih cepat & efisien
        DOCKER_BUILDKIT = '1'
    }

    stages {
        stage('Checkout') {
            steps {
                // Tarik source code dari repositori GitHub backend
                checkout scm
            }
        }

        stage('Download & Verify Dependencies') {
            steps {
                // Mengunduh dan memverifikasi integritas package/library di go.mod
                sh 'go mod download'
                sh 'go mod verify'
            }
        }

        stage('Code Analysis (Vet)') {
            steps {
                // Validasi struktur kode statis Go
                sh 'go vet ./...'
            }
        }

        stage('Unit Testing') {
            steps {
                // Menjalankan unit test otomatis (gagal jika ada test yang error)
                sh 'go test -v ./...'
            }
        }

        stage('Build Docker Images (API & Worker)') {
            steps {
                // Build multi-stage Docker image untuk target api dan worker dengan tag :latest & :BUILD_NUMBER
                sh """
                    docker build --target api \
                        -t ${API_IMAGE_NAME}:latest \
                        -t ${API_IMAGE_NAME}:${BUILD_NUMBER} .
                    docker build --target worker \
                        -t ${WORKER_IMAGE_NAME}:latest \
                        -t ${WORKER_IMAGE_NAME}:${BUILD_NUMBER} .
                """
            }
        }

        stage('Deploy ke Server (Docker Compose)') {
            steps {
                // Salin docker-compose.yml ke DEPLOY_DIR, validasi .env, lalu restart container
                sh '''
                    set -euo pipefail

                    mkdir -p "${DEPLOY_DIR}/seeds"
                    install -D -m 644 docker-compose.yml "${DEPLOY_DIR}/docker-compose.yml"

                    if [ ! -f "${DEPLOY_DIR}/.env" ]; then
                        echo "ERROR: File ${DEPLOY_DIR}/.env tidak ditemukan. Harap buat file .env di server terlebih dahulu."
                        exit 1
                    fi

                    docker compose \
                        -f "${DEPLOY_DIR}/docker-compose.yml" \
                        --project-directory "${DEPLOY_DIR}" \
                        up -d --no-build --remove-orphans

                    docker compose \
                        -f "${DEPLOY_DIR}/docker-compose.yml" \
                        --project-directory "${DEPLOY_DIR}" \
                        ps

                    # Bersihkan dangling image sisa build lama agar disk server tidak penuh
                    docker image prune -f
                '''
            }
        }
    }

    post {
        success {
            echo '===================================================='
            echo ' SUCCESS: Build & Deploy Docker Backend Berhasil!   '
            echo " Images: ${API_IMAGE_NAME}:${BUILD_NUMBER}, ${WORKER_IMAGE_NAME}:${BUILD_NUMBER}"
            echo '===================================================='
        }
        failure {
            echo '===================================================='
            echo ' FAILED: Build/Deploy Docker Backend Gagal.         '
            echo ' Silakan periksa console log di atas.               '
            echo '===================================================='
        }
    }
}
