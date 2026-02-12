# Test Terraform with intentional CIS AWS violations
# Used to test IntendCloud Audit functionality

provider "aws" {
  region = "us-east-1"
}

# VIOLATION: CIS-2.1.1 - S3 bucket without encryption
resource "aws_s3_bucket" "insecure_bucket" {
  bucket = "my-insecure-test-bucket"

  # Missing: server_side_encryption_configuration

  tags = {
    Environment = "test"
    Purpose     = "audit-testing"
  }
}

# VIOLATION: CIS-3.1 - No CloudTrail enabled
# (absence of CloudTrail resource is a violation)

# VIOLATION: CIS-4.3 - Security group allows unrestricted ingress
resource "aws_security_group" "overly_permissive" {
  name        = "test-overly-permissive-sg"
  description = "Security group with unrestricted access"

  ingress {
    from_port   = 0
    to_port     = 65535
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"] # VIOLATION: Open to the internet
  }

  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }
}

# VIOLATION: CIS-2.3.1 - RDS without encryption
resource "aws_db_instance" "insecure_db" {
  identifier          = "test-insecure-db"
  engine              = "postgres"
  engine_version      = "14.7"
  instance_class      = "db.t3.micro"
  allocated_storage   = 20
  username            = "admin"
  password            = "insecurepassword123" # VIOLATION: Hardcoded password
  skip_final_snapshot = true

  # Missing: storage_encrypted = true
}

# VIOLATION: CIS-3.2 - CloudTrail log file validation not enabled
# (even if CloudTrail exists, without log file validation it's a violation)

# COMPLIANT: S3 bucket with proper encryption
resource "aws_s3_bucket" "secure_bucket" {
  bucket = "my-secure-test-bucket"

  tags = {
    Environment = "test"
    Purpose     = "audit-testing-compliant"
  }
}

resource "aws_s3_bucket_server_side_encryption_configuration" "secure_bucket_encryption" {
  bucket = aws_s3_bucket.secure_bucket.id

  rule {
    apply_server_side_encryption_by_default {
      sse_algorithm = "AES256"
    }
  }
}

# VIOLATION: CIS-1.14 - IAM user with access keys
resource "aws_iam_user" "test_user" {
  name = "test-user-with-keys"
}

resource "aws_iam_access_key" "test_user_key" {
  user = aws_iam_user.test_user.name
  # VIOLATION: Access keys should not be created for users
}
