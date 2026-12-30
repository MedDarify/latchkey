// Source → checks → images → smoke test → deploy (only when asked).
// Every step runs in Docker, so Jenkins itself needs no Go, Node.js or Terraform.
// To deploy, Jenkins never touches the cluster: it writes the new version into a git repository, and Argo CD does the rest.
pipeline {
    agent any

    parameters {
        booleanParam(name: 'DEPLOY', defaultValue: false, description: 'Also bring the new version to the cluster.')
    }

    options {
        timestamps()
        skipDefaultCheckout()
        disableConcurrentBuilds()
        timeout(time: 40, unit: 'MINUTES')
        buildDiscarder(logRotator(numToKeepStr: '20'))
    }

    environment {
        CI_NAME = "latchkey-ci-${BUILD_NUMBER}"
        BACK_CHECK = "latchkey-backend-check:${BUILD_NUMBER}"
        FRONT_CHECK = "latchkey-frontend-check:${BUILD_NUMBER}"
        // docker-compose.yml names both images with it.
        IMAGE_TAG = "${BUILD_NUMBER}"
        // docker-compose.yml asks for these, also for a command that does not use them.
        POSTGRES_PASSWORD = 'ci'
        SECRET = 'only-for-the-smoke-test'
    }

    stages {
        stage('Source') {
            steps {
                script {
                    if (fileExists('/project/Jenkinsfile')) {
                        // The job in ci/jenkins.yaml: the folder on this computer, without secrets, state and build output.
                        sh 'rm -rf latchkey && mkdir latchkey && tar -C /project --exclude=./.env --exclude=./docs/screens --exclude=./docs/logos --exclude=./deploy/state --exclude=.terraform --exclude="*.tfstate*" --exclude=node_modules --exclude=.next --exclude=reports -cf - . | tar -C latchkey -xf -'
                    } else {
                        checkout scm
                    }
                    env.APP = fileExists('latchkey/docker-compose.yml') ? 'latchkey' : '.'
                }
            }
        }

        stage('Check images') {
            parallel {
                stage('Back end') { steps { dir("${env.APP}/backend") { sh 'docker build --progress=plain --target check -t $BACK_CHECK .' } } }
                stage('Front end') { steps { dir("${env.APP}/frontend") { sh 'docker build --progress=plain --target check -t $FRONT_CHECK .' } } }
                stage('Tools') { steps { dir("${env.APP}/deploy") { sh 'docker build --progress=plain -t latchkey-tools -f tools/Dockerfile .' } } }
            }
        }

        stage('Checks') {
            parallel {
                stage('Back end checks') {
                    steps {
                        // Unit tests and whole journeys: all services with a Postgres and a Kafka that live in memory and are thrown away.
                        sh '''
                            docker network create $CI_NAME-net
                            docker run -d --name $CI_NAME-db --network $CI_NAME-net --network-alias db --memory 512m --tmpfs /var/lib/postgresql/data -e POSTGRES_PASSWORD=ci postgres:17-alpine
                            docker run -d --name $CI_NAME-kafka --network $CI_NAME-net --network-alias kafka --memory 768m --tmpfs /var/lib/kafka/data:uid=1000 \
                                -e KAFKA_NODE_ID=1 -e KAFKA_PROCESS_ROLES=broker,controller -e KAFKA_CONTROLLER_QUORUM_VOTERS=1@localhost:9093 -e KAFKA_CONTROLLER_LISTENER_NAMES=CONTROLLER \
                                -e KAFKA_LISTENERS=PLAINTEXT://:9092,CONTROLLER://:9093 -e KAFKA_ADVERTISED_LISTENERS=PLAINTEXT://kafka:9092 -e KAFKA_LISTENER_SECURITY_PROTOCOL_MAP=PLAINTEXT:PLAINTEXT,CONTROLLER:PLAINTEXT \
                                -e KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR=1 -e KAFKA_TRANSACTION_STATE_LOG_REPLICATION_FACTOR=1 -e KAFKA_TRANSACTION_STATE_LOG_MIN_ISR=1 \
                                -e KAFKA_GROUP_INITIAL_REBALANCE_DELAY_MS=0 -e KAFKA_AUTO_CREATE_TOPICS_ENABLE=false -e KAFKA_LOG_DIRS=/var/lib/kafka/data -e KAFKA_HEAP_OPTS="-Xms256m -Xmx384m" \
                                apache/kafka:4.4.0
                            for i in $(seq 30); do docker exec $CI_NAME-db pg_isready -h 127.0.0.1 -q && break; sleep 1; done
                            for i in $(seq 30); do docker exec $CI_NAME-kafka nc -z localhost 9092 && break; sleep 1; done
                            docker create --name $CI_NAME-back --network $CI_NAME-net -v latchkey-go-cache:/root/.cache/go-build -e TEST_POSTGRES=postgres://postgres:ci@db:5432/ -e TEST_KAFKA=kafka:9092 $BACK_CHECK
                            # Two tests look outside this folder: at the types of the web app, and at the photos and their makers.
                            docker cp -q $APP/frontend $CI_NAME-back:/frontend
                            docker cp -q $APP/docs $CI_NAME-back:/docs
                            docker start -a $CI_NAME-back
                        '''
                    }
                    post { always { dir("${env.APP}/backend") { sh 'rm -rf reports && docker cp -q $CI_NAME-back:/src/reports . || true'; junit testResults: 'reports/*.xml', allowEmptyResults: true } } }
                }
                stage('Front end checks') {
                    steps { sh 'docker run --name $CI_NAME-front $FRONT_CHECK' }
                    post { always { dir("${env.APP}/frontend") { sh 'rm -rf reports && docker cp -q $CI_NAME-front:/app/reports . || true'; junit testResults: 'reports/*.xml', allowEmptyResults: true } } }
                }
                stage('Deployment checks') {
                    // The Helm chart, Terraform and Ansible.
                    steps { sh 'tar -C $APP -cf - deploy | docker run --rm -i latchkey-tools sh -c "mkdir /work && tar -C /work -xf - && sh /work/deploy/check.sh"' }
                }
            }
        }

        stage('Images') {
            steps { dir(env.APP) { sh 'docker compose build people web' } }
        }

        stage('Smoke test') {
            steps {
                dir(env.APP) {
                    // The whole app once more under another name, on free ports, with an empty database, an empty Kafka and the sample.
                    sh '''
                        export SAMPLE_PASSWORD=smoke-test-only OTLP_ENDPOINT= DB_PORT=0 KAFKA_PORT=0 API_PORT=0 WEB_PORT=0
                        docker compose -p $CI_NAME up -d --no-build --wait db kafka people homes trips money post demand gateway web
                        docker compose -p $CI_NAME exec -T -e SAMPLE_PASSWORD -e EXPECT=$IMAGE_TAG -e SITE=http://127.0.0.1:3000 web node --input-type=module - < ci/smoke.mjs
                    '''
                }
            }
            post {
                failure { dir(env.APP) { sh 'docker compose -p $CI_NAME logs --tail 40 || true' } }
                // Last of all, so the lines above still find the containers.
                cleanup { dir(env.APP) { sh 'docker compose -p $CI_NAME down -v --remove-orphans || true' } }
            }
        }

        stage('Deploy') {
            when { expression { params.DEPLOY } }
            steps {
                sh '''
                    for part in backend frontend; do
                        docker tag latchkey-$part:$IMAGE_TAG localhost:$REGISTRY_PORT/latchkey/$part:$IMAGE_TAG
                        docker push -q localhost:$REGISTRY_PORT/latchkey/$part:$IMAGE_TAG
                        docker image rm localhost:$REGISTRY_PORT/latchkey/$part:$IMAGE_TAG
                    done
                '''
                withCredentials([gitUsernamePassword(credentialsId: 'deploy-repository')]) {
                    // The chart goes along, so a change of the chart is deployed the same way as a change of the code.
                    sh '''
                        rm -rf release && git clone -q --depth 1 http://latchkey-gitea:3000/latchkey/deploy.git release
                        rm -rf release/chart && cp -R $APP/deploy/chart release/chart
                        sed -i "s/^  tag: .*/  tag: \\"$IMAGE_TAG\\"/" release/chart/values.yaml
                        cd release && git add -A
                        git -c user.name=Jenkins -c user.email=jenkins@latchkey.test commit -q -m "Version $IMAGE_TAG" && git push -q
                    '''
                }
                // Argo CD looks at the repository every 30 seconds. This waits until the new version answers, then uses it like a guest.
                sh '''
                    docker run --rm -i --network kind -e SAMPLE_PASSWORD -e EXPECT=$IMAGE_TAG -e WAIT=600 -e SITE=http://latchkey-control-plane:30390 \
                        node:24-alpine node --input-type=module - < $APP/ci/smoke.mjs
                '''
            }
        }
    }

    post {
        always {
            // Only what this build made.
            sh '''
                docker rm -fv $CI_NAME-back $CI_NAME-front $CI_NAME-db $CI_NAME-kafka >/dev/null 2>&1 || true
                docker network rm $CI_NAME-net >/dev/null 2>&1 || true
                docker image rm $BACK_CHECK $FRONT_CHECK latchkey-backend:$IMAGE_TAG latchkey-frontend:$IMAGE_TAG >/dev/null 2>&1 || true
            '''
        }
    }
}
