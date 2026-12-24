resource "aws_s3_bucket" "planted" {
  bucket = "planted-trivy-control"
}

resource "aws_s3_bucket_public_access_block" "planted" {
  bucket                  = aws_s3_bucket.planted.id
  block_public_acls       = false
  block_public_policy     = false
  ignore_public_acls      = false
  restrict_public_buckets = false
}
