package googledrive

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"path"
	"path/filepath"

	"golang.org/x/oauth2"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"
)

type GoogleDrive struct {
	token  *oauth2.Token
	config *oauth2.Config

	callback func(error)
}

func New(
	token *oauth2.Token,
	config *oauth2.Config,
	callback func(error),
) GoogleDrive {
	return GoogleDrive{
		token:    token,
		config:   config,
		callback: callback,
	}
}

func (gd GoogleDrive) UpsertFile(ctx context.Context, folderName, fileName string, contents io.Reader) {
	client := gd.config.Client(ctx, gd.token)

	srv, err := drive.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		gd.callback(fmt.Errorf("unable to create Google drive service %w", err))
		return
	}

	folderId, err := getFolderIDByName(ctx, srv, folderName)
	if err != nil {
		gd.callback(fmt.Errorf("getting folder id for %s %w", folderName, err))
		return
	}

	fileId, err := getFileIDByName(ctx, srv, folderId, fileName)
	if err != nil {
		if errors.Is(err, fileNotFound) {
			err = createDriveFile(ctx, srv, folderId, fileName, contents)
			if err != nil {
				gd.callback(fmt.Errorf("creating drive file %s %w", fileName, err))
				return
			}
		}
		gd.callback(fmt.Errorf("getting file id for %s %w", path.Join(folderName, fileName), err))
		return
	}

	err = updateDriveFile(ctx, srv, folderId, fileId, fileName, contents)
	if err != nil {
		gd.callback(fmt.Errorf("updating drive file %s %w", fileName, err))
		return
	}
}

func getMimeByName(fileName string) string {
	ext := filepath.Ext(fileName)
	return mime.TypeByExtension(ext)
}

func createDriveFile(ctx context.Context, srv *drive.Service, folderId, fileName string, contents io.Reader) error {
	mimeType := getMimeByName(fileName)

	fileMetadata := &drive.File{
		Name:     fileName,
		MimeType: mimeType,
		Parents:  []string{folderId},
	}

	_, err := srv.Files.Create(fileMetadata).
		Context(ctx).
		Media(contents).
		Do()
	if err != nil {
		return fmt.Errorf("creating %s s %w", fileMetadata.Name, err)
	}

	return nil
}

func updateDriveFile(ctx context.Context, srv *drive.Service, pathId, fileId, fileName string, contents io.Reader) error {
	mimeType := getMimeByName(fileName)

	fileMetadata := &drive.File{}
	_, err := srv.Files.
		Update(fileId, fileMetadata).
		Context(ctx).
		Media(contents, googleapi.ContentType(mimeType)).
		Do()
	if err != nil {
		return fmt.Errorf("updating %s s %w", fileMetadata.Name, err)
	}

	return nil
}

func getFolderIDByName(ctx context.Context, srv *drive.Service, folderName string) (string, error) {
	// The query to search for a folder by name and MIME type, excluding trashed items.
	query := fmt.Sprintf("name='%s' and 'root' in parents and mimeType='application/vnd.google-apps.folder' and trashed=false", folderName)

	// Call the Drive API's files.list method.
	// We only request the 'files(id)' field to minimize the response payload.
	r, err := srv.Files.List().
		Context(ctx).
		Q(query).
		Fields("files(id)").
		Do()
	if err != nil {
		return "", fmt.Errorf("failed to retrieve folders: %w", err)
	}

	if len(r.Files) == 0 {
		return "", fmt.Errorf("folder not found: %s", folderName)
	}

	// Note: Folder names are not guaranteed to be unique.
	// This code returns the ID of the first matching folder found.
	id := r.Files[0].Id

	return id, nil
}

var fileNotFound = errors.New("file not found")

func getFileIDByName(ctx context.Context, srv *drive.Service, folderID, fileName string) (string, error) {
	query := fmt.Sprintf("'%s' in parents and name = '%s' and trashed = false", folderID, fileName)

	// Use Files.List with the query
	r, err := srv.Files.List().
		Context(ctx).
		Q(query).
		Fields("files(id, name)"). // Request only necessary fields
		Do()
	if err != nil {
		return "", fmt.Errorf("failed to retrieve files: %v", err)
	}

	if len(r.Files) == 0 {
		return "", fmt.Errorf("file not found: %s %w", fileName, fileNotFound)
	}

	// Note: File names are not guaranteed to be unique.
	// This code returns the ID of the first matching file found.
	id := r.Files[0].Id

	return id, nil
}
