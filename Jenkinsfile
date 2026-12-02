pipeline {
    agent any

    environment {
        DOCKERHUB_REPO = 'eman768/go-pipeline'
        IMAGE_TAG      = "${env.BUILD_NUMBER}"
        SCANNER_HOME   = tool 'sonar-scanner'
    }

    stages {
        stage('Checkout') {
            steps {
                checkout scm
            }
        }

        stage('Test') {
            steps {
                sh 'go version'
                sh 'go test ./... -coverprofile=coverage.out'
                sh 'go tool cover -func=coverage.out | tail -n 1'
            }
        }

        stage('SonarQube Analysis') {
            steps {
                withSonarQubeEnv('sonarqube') {
                    sh '$SCANNER_HOME/bin/sonar-scanner'
                }
            }
        }

        stage('Quality Gate') {
            steps {
                timeout(time: 5, unit: 'MINUTES') {
                    waitForQualityGate abortPipeline: true
                }
            }
        }

        stage('Build Image') {
            steps {
                sh 'docker build -t $DOCKERHUB_REPO:$IMAGE_TAG -t $DOCKERHUB_REPO:latest .'
            }
        }

        stage('Trivy Scan') {
            steps {
                // Report: show HIGH and CRITICAL findings, never fails the build
                sh '''
                    docker run --rm \
                        -v /var/run/docker.sock:/var/run/docker.sock \
                        -v trivy-cache:/root/.cache/ \
                        aquasec/trivy:latest image \
                        --no-progress \
                        --timeout 20m \
                        --severity HIGH,CRITICAL \
                        --exit-code 0 \
                        $DOCKERHUB_REPO:$IMAGE_TAG
                '''
                // Gate: fail the pipeline if any CRITICAL vulnerability is found
                sh '''
                    docker run --rm \
                        -v /var/run/docker.sock:/var/run/docker.sock \
                        -v trivy-cache:/root/.cache/ \
                        aquasec/trivy:latest image \
                        --no-progress \
                        --timeout 20m \
                        --severity CRITICAL \
                        --exit-code 1 \
                        $DOCKERHUB_REPO:$IMAGE_TAG
                '''
            }
        }

        stage('Smoke Test') {
            steps {
                sh '''
                    docker rm -f smoke-$BUILD_NUMBER || true
                    docker run -d --name smoke-$BUILD_NUMBER $DOCKERHUB_REPO:$IMAGE_TAG
                    sleep 3
                    docker exec smoke-$BUILD_NUMBER wget -qO- http://localhost:3000/health
                '''
            }
            post {
                always {
                    sh 'docker rm -f smoke-$BUILD_NUMBER || true'
                }
            }
        }

        stage('Push to Docker Hub') {
            steps {
                withCredentials([usernamePassword(credentialsId: 'dockerhub-creds',
                                                  usernameVariable: 'DH_USER',
                                                  passwordVariable: 'DH_PASS')]) {
                    sh '''
                        echo "$DH_PASS" | docker login -u "$DH_USER" --password-stdin
                        docker push $DOCKERHUB_REPO:$IMAGE_TAG
                        docker push $DOCKERHUB_REPO:latest
                    '''
                }
            }
            post {
                always {
                    sh 'docker logout || true'
                }
            }
        }
    }
}