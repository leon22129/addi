FROM almalinux:9-minimal

# Build arguments from GitHub Action
ARG GCP_PROJECT_ID
ARG VM_INSTANCE_NAME
ARG VM_ZONE
ARG SERVICE_ACCOUNT

# Set environment variables from build args
ENV GCP_PROJECT_ID=${GCP_PROJECT_ID}
ENV VM_INSTANCE_NAME=${VM_INSTANCE_NAME}
ENV VM_ZONE=${VM_ZONE}
ENV SERVICE_ACCOUNT=${SERVICE_ACCOUNT}

# Update and install only essential packages
RUN microdnf update -y && \
    microdnf install -y \
        rsync \
        openssh-clients \
        python3 \
        python3-pip \
        bash \
        ca-certificates \
        openssl \
        wget \
        tar \
        gzip \
        gcc \
        alsa-lib \
        make && \
    microdnf clean all

# Python packages for CICD
RUN pip3 install --upgrade \
    google-cloud-os-login \
    requests \
    google-api-python-client \
    google-auth \
    google-auth-httplib2 \
    google-cloud-compute

# Install Go
RUN wget https://go.dev/dl/go1.23.1.linux-amd64.tar.gz && \
    tar -C /usr/local -xzf go1.23.1.linux-amd64.tar.gz && \
    rm go1.23.1.linux-amd64.tar.gz
ENV PATH="/usr/local/go/bin:${PATH}"

# Set workdir to root for build
WORKDIR /

# Copy source code to root
COPY . .

RUN go mod download && \
    export SPEECHSDK_ROOT="$HOME/speechsdk" && \
    mkdir -p "$SPEECHSDK_ROOT" && \
    wget -O SpeechSDK-Linux.tar.gz https://aka.ms/csspeech/linuxbinary && \
    tar --strip 1 -xzf SpeechSDK-Linux.tar.gz -C "$SPEECHSDK_ROOT" && \
    export CGO_CFLAGS="-I$SPEECHSDK_ROOT/include/c_api" && \
    export CGO_LDFLAGS="-L$SPEECHSDK_ROOT/lib/x64 -lMicrosoft.CognitiveServices.Speech.core" && \
    export LD_LIBRARY_PATH="$SPEECHSDK_ROOT/lib/x64:$LD_LIBRARY_PATH" && \
    go build -o Translator && \
    chmod +x Translator

# Create new directory for deployment
RUN mkdir -p /app
WORKDIR /app

# Copy the built binary, CICD directory, and config file to the new directory
RUN mv /Translator .
COPY CICD ./CICD
COPY config.json .

EXPOSE 8080

RUN chmod +x ./CICD/entrypoint.sh
ENTRYPOINT ["./CICD/entrypoint.sh"]