class Clabok < Formula
  desc "Command-line authoring tool for structured Markdown books"
  homepage "https://github.com/Blue-Alien-Tec/clabok"
  version "1.3.0"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/Blue-Alien-Tec/clabok/releases/download/v1.3.0/pecia_1.3.0_darwin_arm64.tar.gz"
      sha256 "3171bbb3adc83fa4681c041fcd86afcff98cf98ff93e68f02898b19a03dbde01"
    else
      url "https://github.com/Blue-Alien-Tec/clabok/releases/download/v1.3.0/pecia_1.3.0_darwin_amd64.tar.gz"
      sha256 "eb523f89827ebf5062f36c5eb0cf5fb231b9c2339ed76ad831fb73969aaa0086"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/Blue-Alien-Tec/clabok/releases/download/v1.3.0/pecia_1.3.0_linux_arm64.tar.gz"
      sha256 "0644fbd4d945e9d45bf395cd87d3ab819f517c869221b67d1fe7f4b6b194a416"
    else
      url "https://github.com/Blue-Alien-Tec/clabok/releases/download/v1.3.0/pecia_1.3.0_linux_amd64.tar.gz"
      sha256 "3c1ab1c8b3a6406074770dfe8c4c9e47e1c80a32b884a7def2ae1262c39118f5"
    end
  end

  def install
    bin.install "pecia"
  end

  test do
    system "#{bin}/pecia", "version"
  end
end
