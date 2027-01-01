class Clabok < Formula
  desc "Command-line authoring tool for structured Markdown books"
  homepage "https://github.com/Blue-Alien-Tec/clabok"
  version "1.2.0"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/Blue-Alien-Tec/clabok/releases/download/v1.2.0/pecia_1.2.0_darwin_arm64.tar.gz"
      sha256 "5e840b682b747eee012b3c970823caa8d7053ee5b4f33d5d4ee680dd18afd6e0"
    else
      url "https://github.com/Blue-Alien-Tec/clabok/releases/download/v1.2.0/pecia_1.2.0_darwin_amd64.tar.gz"
      sha256 "dc1254470bcfa9d6b2de1341c7c0b83fca92a7eda1fc36eb5a59408ad72c570c"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/Blue-Alien-Tec/clabok/releases/download/v1.2.0/pecia_1.2.0_linux_arm64.tar.gz"
      sha256 "dcf3b27ebde41b47d2e5a9ab772f5970389c08fd46e4b0a9111689a87d84a9a1"
    else
      url "https://github.com/Blue-Alien-Tec/clabok/releases/download/v1.2.0/pecia_1.2.0_linux_amd64.tar.gz"
      sha256 "21cfb8013da6da33f7eeddcfb1dd2e31cd305077a92dbeb5c2e2969bd8e42c7d"
    end
  end

  def install
    bin.install "pecia"
  end

  test do
    system "#{bin}/pecia", "version"
  end
end
