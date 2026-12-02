pipeline {
    agent any

    environment {
        IMAGE_NAME = 'go-pipeline'
        IMAGE_TAG  = "${env.BUILD_NUMBER}"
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
                sh 'go test ./... -cover'
            }
        }

        stage('Build Image') {
            steps {
                sh 'docker build -t $IMAGE_NAME:$IMAGE_TAG .'
            }
        }

        stage('Smoke Test') {
            steps {
                sh '''
                    docker rm -f smoke-$BUILD_NUMBER || true
                    docker run -d --name smoke-$BUILD_NUMBER $IMAGE_NAME:$IMAGE_TAG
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
    }
}