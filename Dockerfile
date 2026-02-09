# Stage 1: Get Go binaries
FROM golang:1.25 AS builder

# Stage 2: Build the Ubuntu development environment
FROM ubuntu:latest


ARG http_proxy
ARG https_proxy
ARG no_proxy
ENV http_proxy=${http_proxy} \
    https_proxy=${https_proxy} \
    no_proxy=${no_proxy}

    
# Use Aliyun mirror (Fixes 502 Bad Gateway and speed issues in China)
RUN sed -i 's@//.*archive.ubuntu.com@//mirrors.aliyun.com@g' /etc/apt/sources.list.d/ubuntu.sources \
 && sed -i 's@//.*security.ubuntu.com@//mirrors.aliyun.com@g' /etc/apt/sources.list.d/ubuntu.sources

# Avoid prompts during package installation
ENV DEBIAN_FRONTEND=noninteractive




# Update and install dependencies
RUN apt-get update && apt-get install -y \
    git \
    build-essential \
    curl \
    wget \
    zsh \
    vim \
    dos2unix \
    nano \
    && rm -rf /var/lib/apt/lists/*

RUN curl -fsSL https://deb.nodesource.com/setup_20.x | bash - \
 && apt-get install -y nodejs \
 && node -v \
 && npm -v \
 && rm -rf /var/lib/apt/lists/*

# Set Go environment variables
ENV PATH="/usr/local/go/bin:${PATH}"
ENV GOROOT="/usr/local/go"
ENV GOPATH="/go"
ENV PATH="${GOPATH}/bin:${PATH}"
ENV GO111MODULE=on
ENV GOPROXY=https://goproxy.cn,direct
ENV GOMODCACHE="/go/pkg/mod"
ENV GOCACHE="/go/cache"

# Copy Go binaries from the builder stage
COPY --from=builder /usr/local/go /usr/local/go

# Check Go version
RUN go version

# Install air for live reloading
# RUN go install github.com/air-verse/air@latest

# Install oh-my-zsh, plugins, and custom config
RUN sh -c "$(curl -fsSL https://raw.githubusercontent.com/ohmyzsh/ohmyzsh/master/tools/install.sh)" "" --unattended

RUN git clone --depth=1 https://github.com/romkatv/powerlevel10k.git "${ZSH_CUSTOM:-$HOME/.oh-my-zsh/custom}/themes/powerlevel10k"

# Install helpful zsh plugins
RUN git clone https://github.com/zsh-users/zsh-autosuggestions ${ZSH_CUSTOM:-~/.oh-my-zsh/custom}/plugins/zsh-autosuggestions
RUN git clone https://github.com/zsh-users/zsh-syntax-highlighting.git ${ZSH_CUSTOM:-~/.oh-my-zsh/custom}/plugins/zsh-syntax-highlighting
RUN git clone https://github.com/zsh-users/zsh-completions.git ${ZSH_CUSTOM:-~/.oh-my-zsh/custom}/plugins/zsh-completions



# Copy template zshrc
COPY scripts/.zshrc /root/.zshrc
RUN dos2unix /root/.zshrc

COPY scripts/.p10k.zsh /root/.p10k.zsh
RUN dos2unix /root/.p10k.zsh

# Set zsh as default shell
RUN chsh -s $(which zsh)

WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the source code
COPY . .

# Expose port 80
EXPOSE 80

# Keep the container running
CMD ["sleep", "infinity"]
