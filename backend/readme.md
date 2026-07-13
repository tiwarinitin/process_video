1. Bit rate streaming for the audio stream for example for a bitrate of 192K means 192kb data is required to represent 1 sec of audio.
2. Similarly for the video bit rate it implies same how much data is required to play 1 sec of video.

3. Golang-Migrate Installation:
    * curl -fsSL https://packagecloud.io/golang-migrate/migrate/gpgkey | sudo gpg --dearmor -o /etc/apt/keyrings/* * migrate.gpg

    * echo "deb [signed-by=/etc/apt/keyrings/migrate.gpg] https://packagecloud.io/golang-migrate/migrate/ubuntu/ $(lsb_release -sc) main" | sudo tee /etc/apt/sources.list.d/migrate.list
    
    * sudo apt-get update
    * sudo apt-get install -y migrate

4. Floci AWS SET-UP env:
        export AWS_ENDPOINT_URL=http://localhost:4566
        export AWS_DEFAULT_REGION=us-east-1
        export AWS_ACCESS_KEY_ID=test
        export AWS_SECRET_ACCESS_KEY=test

5.  Start the floci set up:
        floci start 
    
6.  Create S3 bucket for local testing with "my-bucket" as the bucket name: 
        aws s3 mb s3://my-bucket --endpoint-url=http://localhost:4566

7. List the s3 bucket files for the test bucket: 
        aws s3 ls s3://my-bucket --endpoint-url=http://localhost:4566

    
