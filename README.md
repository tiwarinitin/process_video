# process_video
Video Upload and Video Watching App
We should calculate the duration of the video while doing the transcoding process which is one of the required meta data for the video and update it in the db.



# database configurations and tools for the production uses:
We will be using the golang-migrate to manage the migrations we will do it with the cli tool the command to install the cli tool for the golang migrate with the postgress driver is given below. 
<!-- go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest -->

For this we need to have the migrations file in one of the folders. this cli tool will manage the migrations with manual commands that can be integrated in the makefiles for the ci-cd pipelines.