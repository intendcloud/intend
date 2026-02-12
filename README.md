# IntendCloud Audit - Free Compliance Scanning

[![Release](https://img.shields.io/github/v/release/intendcloud/intend)](https://github.com/intendcloud/intend/releases)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/intendcloud/intend)](https://goreportcard.com/report/github.com/intendcloud/intend)

**Scan Terraform/IaC and live cloud environments for compliance violations against CIS benchmarks.**

Free, open-source CLI tool that helps you maintain compliant cloud infrastructure.

## 🎯 Features

- ✅ **CIS Benchmarks** - AWS, Azure, GCP foundations (free forever)
- ✅ **Terraform/IaC Scanning** - Checkov integration for infrastructure-as-code
- ✅ **AWS Runtime Scanning** - Prowler integration (coming soon)
- ✅ **Multiple Output Formats** - JSON, HTML, CSV
- ✅ **CI/CD Integration** - Works with GitHub Actions, GitLab CI, Jenkins
- ✅ **No Cloud API Required** - Scan Terraform code offline

## 📦 Installation

### macOS / Linux (Homebrew)
```bash
brew tap intendcloud/tap
brew install intend
```

### Manual Download
Download pre-built binaries from [releases page](https://github.com/intendcloud/intend/releases).

### Build from Source
```bash
git clone https://github.com/intendcloud/intend.git
cd intend
go build -o intend .
```

## 🚀 Quick Start

### 1. Install Scanner (Optional)
```bash
pip3 install checkov
```

### 2. Scan Terraform Code
```bash
intend audit --terraform-dir ./my-infrastructure --frameworks cis-aws
```

### 3. Generate HTML Report
```bash
intend audit \
  --terraform-dir ./my-infrastructure \
  --frameworks cis-aws \
  --format html \
  --output compliance-report.html
```

## 📊 Supported Frameworks

| Framework | Status | Controls | Cost |
|-----------|--------|----------|------|
| **CIS AWS Foundations v3.0.0** | ✅ Available | 120 | FREE |
| **CIS Azure Foundations v2.0.0** | 🚧 Coming Soon | 280 | FREE |
| **CIS GCP Foundations v2.0.0** | 🚧 Coming Soon | 190 | FREE |
| **SOC 2** | 🔒 Enterprise | 200+ | [Paid](https://intendcloud.com) |
| **ISO 27001:2022** | 🔒 Enterprise | 180+ | [Paid](https://intendcloud.com) |
| **PCI-DSS v4.0** | 🔒 Enterprise | 300+ | [Paid](https://intendcloud.com) |
| **NIST 800-53 Rev 5** | 🔒 Enterprise | 1000+ | [Paid](https://intendcloud.com) |
| **DORA** | 🔒 Enterprise | 50+ | [Paid](https://intendcloud.com) |

## 💡 Usage Examples

### Basic Scan
```bash
intend audit --terraform-dir ./infra --frameworks cis-aws
```

### Multiple Frameworks
```bash
intend audit --terraform-dir ./infra --frameworks cis-aws,cis-azure
```

### Custom Output
```bash
intend audit \
  --terraform-dir ./infra \
  --frameworks cis-aws \
  --format json \
  --output report.json
```

### CI/CD Integration (GitHub Actions)
```yaml
name: Compliance Scan
on: [pull_request]

jobs:
  compliance:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Install IntendCloud Audit
        run: |
          brew tap intendcloud/tap
          brew install intend
      
      - name: Run Compliance Scan
        run: |
          intend audit \
            --terraform-dir ./terraform \
            --frameworks cis-aws \
            --format json \
            --output compliance.json
      
      - name: Upload Report
        uses: actions/upload-artifact@v3
        with:
          name: compliance-report
          path: compliance.json
```

## 🏢 Enterprise Platform

Need more than compliance scanning?

**IntendCloud Platform** includes:
- 🔒 SOC2, ISO 27001, PCI-DSS, NIST, DORA frameworks
- 🚀 Production-ready Terraform modules (AWS, Azure, GCP)
- 🛡️ DevSecOps tooling (CI/CD, SAST/DAST, container security)
- 📋 Infrastructure deployment automation
- 🎯 Compliance-by-design templates

**[Learn More →](https://intendcloud.com)**

## 🔍 How It Works

1. **Scan** - Analyzes your Terraform code using Checkov
2. **Correlate** - Maps findings to CIS control requirements
3. **Report** - Generates compliance reports with pass/fail status
4. **Fix** - Provides remediation guidance for failures

## 🤝 Contributing

We welcome contributions! See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## 📄 License

MIT - See [LICENSE](LICENSE) for details.

## 🔗 Links

- **Website:** https://intendcloud.com
- **Documentation:** https://docs.intendcloud.com
- **Enterprise Platform:** https://github.com/intendcloud/intendcloud-platform (private)
- **Issues:** https://github.com/intendcloud/intend/issues
- **Discussions:** https://github.com/intendcloud/intend/discussions

## 🙏 Acknowledgments

Built with:
- [Checkov](https://github.com/bridgecrewio/checkov) - IaC scanning engine
- [Cobra](https://github.com/spf13/cobra) - CLI framework
- [GoReleaser](https://goreleaser.com/) - Release automation

---

**Made with ❤️ by the IntendCloud team**
