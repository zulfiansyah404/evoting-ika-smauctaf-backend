pipeline {
    agent any

    environment {
        // Target OS & Arsitektur server (Linux 64-bit)
        GOOS = 'linux'
        GOARCH = 'amd64'
        // CGO_ENABLED=0 menghasilkan standalone static binary tanpa dependensi C library di server
        CGO_ENABLED = '0'
        
        // Proxy resmi modul Go
        GOPROXY = 'https://proxy.golang.org,direct'

        // Direktori deployment non-privileged (dimiliki oleh service user)
        DEPLOY_DIR = '/opt/evoting-ika-smauctaf-backend'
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

        stage('Build Binaries (API & Worker)') {
            steps {
                // Kompilasi file binary dari entrypoint ./cmd/api dan ./cmd/worker
                // Flag -s -w untuk memangkas debug symbol sehingga ukuran binary lebih ringan & optimal
                sh 'mkdir -p bin'
                sh 'go build -ldflags="-s -w" -o bin/api ./cmd/api'
                sh 'go build -ldflags="-s -w" -o bin/worker ./cmd/worker'
            }
        }

        stage('Deploy ke Server') {
            steps {
                // Salin dan install binary API serta Worker ke direktori deployment tanpa sudo
                sh 'install -D -m 755 bin/api "${DEPLOY_DIR}/api"'
                sh 'install -D -m 755 bin/worker "${DEPLOY_DIR}/worker"'

                // Restart kedua service jika systemd user service tersedia (non-root)
                sh '''
                    if command -v systemctl >/dev/null 2>&1 && systemctl --user status evoting-ika-smauctaf-backend.service >/dev/null 2>&1; then
                        systemctl --user restart evoting-ika-smauctaf-backend.service
                        systemctl --user restart evoting-ika-smauctaf-worker.service
                    else
                        echo "Binary terpasang di ${DEPLOY_DIR}. Restart service secara terpisah bila menggunakan system-level unit."
                    fi
                '''
            }
        }
    }
    
    post {
        success {
            echo '============================================='
            echo ' SUCCESS: Build API & Worker Golang Berhasil! '
            echo ' Binary output: bin/api, bin/worker          '
            echo '============================================='
            // Simpan binary sebagai artifact build Jenkins
            archiveArtifacts artifacts: 'bin/api,bin/worker', allowEmptyArchive: false
        }
        failure {
            echo '========================================='
            echo ' FAILED: Build Backend Golang Gagal.     '
            echo ' Silakan periksa console log di atas.    '
            echo '========================================='
        }
    }
}