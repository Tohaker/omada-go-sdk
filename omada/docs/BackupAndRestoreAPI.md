# BackupAndRestoreAPI

All URIs are relative to *http://localhost:8088*

Method | HTTP request | Description
------------- | ------------- | -------------
[**BackupData**](BackupAndRestoreAPI.md#backupdata) | **Get** /openapi/v1/{omadacId}/files/maintenance/backup-data | Backup data
[**BackupDataFileServer**](BackupAndRestoreAPI.md#backupdatafileserver) | **Post** /openapi/v1/{omadacId}/maintenance/fileserver/backup-data | Backup data to file server
[**BackupFileServer**](BackupAndRestoreAPI.md#backupfileserver) | **Post** /openapi/v1/{omadacId}/maintenance/backup/file-server | Backup controller config to file server
[**BackupSitesFileServer**](BackupAndRestoreAPI.md#backupsitesfileserver) | **Post** /openapi/v1/{omadacId}/sites/maintenance/multi-backup/file-server | Backup multi sites config to file server
[**BackupSitesSelfServer**](BackupAndRestoreAPI.md#backupsitesselfserver) | **Post** /openapi/v1/{omadacId}/sites/maintenance/multi-backup/self-server | Backup multi sites config to self server
[**CancelBackupData**](BackupAndRestoreAPI.md#cancelbackupdata) | **Post** /openapi/v1/{omadacId}/maintenance/backup-data/cancel | Cancel data backup
[**CreateCloudBackup**](BackupAndRestoreAPI.md#createcloudbackup) | **Post** /openapi/v1/{omadacId}/maintenance/cloud-backups | Create cloud backup
[**DeleteBackupFiles**](BackupAndRestoreAPI.md#deletebackupfiles) | **Post** /openapi/v1/{omadacId}/maintenance/server/backup-file/batch-delete | Batch delete existing backup files
[**DownloadBackupFile**](BackupAndRestoreAPI.md#downloadbackupfile) | **Post** /openapi/v1/{omadacId}/files/maintenance/server/backup-file | Download backup file
[**ExecuteCloudBackupRestore**](BackupAndRestoreAPI.md#executecloudbackuprestore) | **Post** /openapi/v1/{omadacId}/maintenance/cloud-backups/restore | Execute cloud backup restore
[**GetBackupPreCheckResults**](BackupAndRestoreAPI.md#getbackupprecheckresults) | **Get** /openapi/v1/{omadacId}/maintenance/backup/pre-checks | Run backup pre-checks
[**GetControllerBackupResult**](BackupAndRestoreAPI.md#getcontrollerbackupresult) | **Get** /openapi/v1/{omadacId}/maintenance/backup/result | Get controller backup result V2
[**GetLocalDiskBackupFileList**](BackupAndRestoreAPI.md#getlocaldiskbackupfilelist) | **Get** /openapi/v1/{omadacId}/maintenance/local-backups | Get controller backup file list in local disk
[**GetManualBackupFileList**](BackupAndRestoreAPI.md#getmanualbackupfilelist) | **Get** /openapi/v1/{omadacId}/maintenance/backup/file-list | Get manual backup file list of controller level
[**GetRestoreResult**](BackupAndRestoreAPI.md#getrestoreresult) | **Get** /openapi/v1/{omadacId}/maintenance/restore/result | Get controller restore result
[**GetScheduledBackupFileList**](BackupAndRestoreAPI.md#getscheduledbackupfilelist) | **Get** /openapi/v1/{omadacId}/maintenance/auto-backup/file-list | Get scheduled backup file list of controller level
[**GetSelfServerFileList**](BackupAndRestoreAPI.md#getselfserverfilelist) | **Get** /openapi/v1/{omadacId}/maintenance/backup/files | Get controller backup file list in self server
[**GetSelfServerSiteFileList**](BackupAndRestoreAPI.md#getselfserversitefilelist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/maintenance/backup/files | Get site backup file list in self server
[**GetSiteBackupResult**](BackupAndRestoreAPI.md#getsitebackupresult) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/backup/result | Get site backup result
[**GetSiteManualBackupFileList**](BackupAndRestoreAPI.md#getsitemanualbackupfilelist) | **Get** /openapi/v1/{omadacId}/sites/{siteId}/maintenance/backup/file-list | Get manual backup file list of site level
[**ListCloudBackups**](BackupAndRestoreAPI.md#listcloudbackups) | **Get** /openapi/v1/{omadacId}/maintenance/cloud-backups | List cloud backups
[**RestoreBackupFile**](BackupAndRestoreAPI.md#restorebackupfile) | **Post** /openapi/v1/{omadacId}/maintenance/server/restore | Restore backup file
[**RestoreFileServer**](BackupAndRestoreAPI.md#restorefileserver) | **Post** /openapi/v1/{omadacId}/maintenance/restore/file-server | Restore controller config from file server
[**RestoreLocalDiskBackupFile**](BackupAndRestoreAPI.md#restorelocaldiskbackupfile) | **Post** /openapi/v1/{omadacId}/maintenance/local-backups/restore | Restore controller config from local disk
[**RestoreSiteBackupFile**](BackupAndRestoreAPI.md#restoresitebackupfile) | **Post** /openapi/v1/{omadacId}/sites/{siteId}/maintenance/server/restore | Restore backup file of site
[**RestoreSitesFileServer**](BackupAndRestoreAPI.md#restoresitesfileserver) | **Post** /openapi/v1/{omadacId}/sites/maintenance/multi-restore/file-server | Restore multi sites config from file server
[**RestoreSitesSelfServer**](BackupAndRestoreAPI.md#restoresitesselfserver) | **Post** /openapi/v1/{omadacId}/sites/maintenance/multi-restore/self-server | Restore multi sites config from self server



## BackupData

> OperationResponseBackupFileListVO BackupData(ctx, omadacId).Retention(retention).DataSheets(dataSheets).Execute()

Backup data



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	retention := int32(56) // int32 | Backup data retention, values are as follows: 0 :no limit others:7，30，60，90，180，365 
	dataSheets := []string{"Inner_example"} // []string | Data to backup, values are as follows: knowClient,omadaLog, auditLog

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.BackupData(context.Background(), omadacId).Retention(retention).DataSheets(dataSheets).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.BackupData``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BackupData`: OperationResponseBackupFileListVO
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.BackupData`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBackupDataRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **retention** | **int32** | Backup data retention, values are as follows: 0 :no limit others:7，30，60，90，180，365  | 
 **dataSheets** | **[]string** | Data to backup, values are as follows: knowClient,omadaLog, auditLog | 

### Return type

[**OperationResponseBackupFileListVO**](OperationResponseBackupFileListVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## BackupDataFileServer

> OperationResponseBackupFileListVO BackupDataFileServer(ctx, omadacId).BackupDataFileServerOpenApiVO(backupDataFileServerOpenApiVO).Execute()

Backup data to file server



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	backupDataFileServerOpenApiVO := *openapiclient.NewBackupDataFileServerOpenApiVO(*openapiclient.NewFileServerOpenApiVO("Hostname_example", int32(123), "Protocol_example")) // BackupDataFileServerOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.BackupDataFileServer(context.Background(), omadacId).BackupDataFileServerOpenApiVO(backupDataFileServerOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.BackupDataFileServer``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BackupDataFileServer`: OperationResponseBackupFileListVO
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.BackupDataFileServer`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBackupDataFileServerRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **backupDataFileServerOpenApiVO** | [**BackupDataFileServerOpenApiVO**](BackupDataFileServerOpenApiVO.md) |  | 

### Return type

[**OperationResponseBackupFileListVO**](OperationResponseBackupFileListVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## BackupFileServer

> OperationResponseWithoutResult BackupFileServer(ctx, omadacId).FileServerGlobalBackupVO(fileServerGlobalBackupVO).Execute()

Backup controller config to file server



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	fileServerGlobalBackupVO := *openapiclient.NewFileServerGlobalBackupVO("FilePath_example", *openapiclient.NewFileServerOpenApiVO("Hostname_example", int32(123), "Protocol_example")) // FileServerGlobalBackupVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.BackupFileServer(context.Background(), omadacId).FileServerGlobalBackupVO(fileServerGlobalBackupVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.BackupFileServer``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BackupFileServer`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.BackupFileServer`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBackupFileServerRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **fileServerGlobalBackupVO** | [**FileServerGlobalBackupVO**](FileServerGlobalBackupVO.md) |  | 

### Return type

[**OperationResponseWithoutResult**](OperationResponseWithoutResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## BackupSitesFileServer

> OperationResponseWithoutResult BackupSitesFileServer(ctx, omadacId).FileServerSiteBackupVO(fileServerSiteBackupVO).Execute()

Backup multi sites config to file server



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	fileServerSiteBackupVO := *openapiclient.NewFileServerSiteBackupVO("FilePath_example", *openapiclient.NewFileServerOpenApiVO("Hostname_example", int32(123), "Protocol_example"), []string{"SiteIds_example"}) // FileServerSiteBackupVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.BackupSitesFileServer(context.Background(), omadacId).FileServerSiteBackupVO(fileServerSiteBackupVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.BackupSitesFileServer``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BackupSitesFileServer`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.BackupSitesFileServer`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBackupSitesFileServerRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **fileServerSiteBackupVO** | [**FileServerSiteBackupVO**](FileServerSiteBackupVO.md) |  | 

### Return type

[**OperationResponseWithoutResult**](OperationResponseWithoutResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## BackupSitesSelfServer

> OperationResponseWithoutResult BackupSitesSelfServer(ctx, omadacId).BatchSiteBackupVO(batchSiteBackupVO).Execute()

Backup multi sites config to self server



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	batchSiteBackupVO := *openapiclient.NewBatchSiteBackupVO([]string{"SiteIds_example"}) // BatchSiteBackupVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.BackupSitesSelfServer(context.Background(), omadacId).BatchSiteBackupVO(batchSiteBackupVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.BackupSitesSelfServer``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `BackupSitesSelfServer`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.BackupSitesSelfServer`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiBackupSitesSelfServerRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **batchSiteBackupVO** | [**BatchSiteBackupVO**](BatchSiteBackupVO.md) |  | 

### Return type

[**OperationResponseWithoutResult**](OperationResponseWithoutResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CancelBackupData

> OperationResponseBackupFileListVO CancelBackupData(ctx, omadacId).Execute()

Cancel data backup



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.CancelBackupData(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.CancelBackupData``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CancelBackupData`: OperationResponseBackupFileListVO
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.CancelBackupData`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCancelBackupDataRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseBackupFileListVO**](OperationResponseBackupFileListVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## CreateCloudBackup

> OperationResponseWithoutResult CreateCloudBackup(ctx, omadacId).CloudBackupCreateOpenApiVO(cloudBackupCreateOpenApiVO).Execute()

Create cloud backup



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	cloudBackupCreateOpenApiVO := *openapiclient.NewCloudBackupCreateOpenApiVO() // CloudBackupCreateOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.CreateCloudBackup(context.Background(), omadacId).CloudBackupCreateOpenApiVO(cloudBackupCreateOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.CreateCloudBackup``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `CreateCloudBackup`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.CreateCloudBackup`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiCreateCloudBackupRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **cloudBackupCreateOpenApiVO** | [**CloudBackupCreateOpenApiVO**](CloudBackupCreateOpenApiVO.md) |  | 

### Return type

[**OperationResponseWithoutResult**](OperationResponseWithoutResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DeleteBackupFiles

> OperationResponseWithoutResult DeleteBackupFiles(ctx, omadacId).BackupFileAggregateOpenApiVO(backupFileAggregateOpenApiVO).Execute()

Batch delete existing backup files



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	backupFileAggregateOpenApiVO := *openapiclient.NewBackupFileAggregateOpenApiVO(int32(123)) // BackupFileAggregateOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.DeleteBackupFiles(context.Background(), omadacId).BackupFileAggregateOpenApiVO(backupFileAggregateOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.DeleteBackupFiles``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DeleteBackupFiles`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.DeleteBackupFiles`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDeleteBackupFilesRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **backupFileAggregateOpenApiVO** | [**BackupFileAggregateOpenApiVO**](BackupFileAggregateOpenApiVO.md) |  | 

### Return type

[**OperationResponseWithoutResult**](OperationResponseWithoutResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## DownloadBackupFile

> CloudBackupDownloadUrlOpenApiVO DownloadBackupFile(ctx, omadacId).BackupFileAggregateOpenApiVO(backupFileAggregateOpenApiVO).Execute()

Download backup file



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	backupFileAggregateOpenApiVO := *openapiclient.NewBackupFileAggregateOpenApiVO(int32(123)) // BackupFileAggregateOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.DownloadBackupFile(context.Background(), omadacId).BackupFileAggregateOpenApiVO(backupFileAggregateOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.DownloadBackupFile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `DownloadBackupFile`: CloudBackupDownloadUrlOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.DownloadBackupFile`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiDownloadBackupFileRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **backupFileAggregateOpenApiVO** | [**BackupFileAggregateOpenApiVO**](BackupFileAggregateOpenApiVO.md) |  | 

### Return type

[**CloudBackupDownloadUrlOpenApiVO**](CloudBackupDownloadUrlOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json, application/octet-stream

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ExecuteCloudBackupRestore

> OperationResponseWithoutResult ExecuteCloudBackupRestore(ctx, omadacId).CloudBackupRestoreOpenApiVO(cloudBackupRestoreOpenApiVO).Execute()

Execute cloud backup restore



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	cloudBackupRestoreOpenApiVO := *openapiclient.NewCloudBackupRestoreOpenApiVO("BackupId_example", false, false) // CloudBackupRestoreOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.ExecuteCloudBackupRestore(context.Background(), omadacId).CloudBackupRestoreOpenApiVO(cloudBackupRestoreOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.ExecuteCloudBackupRestore``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ExecuteCloudBackupRestore`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.ExecuteCloudBackupRestore`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiExecuteCloudBackupRestoreRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **cloudBackupRestoreOpenApiVO** | [**CloudBackupRestoreOpenApiVO**](CloudBackupRestoreOpenApiVO.md) |  | 

### Return type

[**OperationResponseWithoutResult**](OperationResponseWithoutResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetBackupPreCheckResults

> OperationResponseBackupPreCheckResultsOpenApiVO GetBackupPreCheckResults(ctx, omadacId).Execute()

Run backup pre-checks



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.GetBackupPreCheckResults(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.GetBackupPreCheckResults``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetBackupPreCheckResults`: OperationResponseBackupPreCheckResultsOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.GetBackupPreCheckResults`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetBackupPreCheckResultsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseBackupPreCheckResultsOpenApiVO**](OperationResponseBackupPreCheckResultsOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetControllerBackupResult

> OperationResponseBackupResultOpenApiV2VO GetControllerBackupResult(ctx, omadacId).ApiVersion(apiVersion).Execute()

Get controller backup result V2



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	apiVersion := "apiVersion_example" // string | API version. Must be set to v2 for this endpoint.

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.GetControllerBackupResult(context.Background(), omadacId).ApiVersion(apiVersion).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.GetControllerBackupResult``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetControllerBackupResult`: OperationResponseBackupResultOpenApiV2VO
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.GetControllerBackupResult`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetControllerBackupResultRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **apiVersion** | **string** | API version. Must be set to v2 for this endpoint. | 

### Return type

[**OperationResponseBackupResultOpenApiV2VO**](OperationResponseBackupResultOpenApiV2VO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetLocalDiskBackupFileList

> OperationResponseLocalBackupFileListOpenApiVO GetLocalDiskBackupFileList(ctx, omadacId).Execute()

Get controller backup file list in local disk



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.GetLocalDiskBackupFileList(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.GetLocalDiskBackupFileList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetLocalDiskBackupFileList`: OperationResponseLocalBackupFileListOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.GetLocalDiskBackupFileList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetLocalDiskBackupFileListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseLocalBackupFileListOpenApiVO**](OperationResponseLocalBackupFileListOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetManualBackupFileList

> OperationResponseGridVOBackupFileInfoOpenApiVO GetManualBackupFileList(ctx, omadacId).Page(page).PageSize(pageSize).SortsBackupTime(sortsBackupTime).FiltersBackupServerSource(filtersBackupServerSource).SearchKey(searchKey).Execute()

Get manual backup file list of controller level



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)
	sortsBackupTime := "sortsBackupTime_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	filtersBackupServerSource := "filtersBackupServerSource_example" // string | Filter query parameters, support field backupServerSource. 0: File Server; 1: Cloud Server (Cloud Based Controller only); 2: Local Disk (Local Controller only); 3: Cloud Backup (Local Controller only). Use ',' to split multiple (optional)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field fileName (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.GetManualBackupFileList(context.Background(), omadacId).Page(page).PageSize(pageSize).SortsBackupTime(sortsBackupTime).FiltersBackupServerSource(filtersBackupServerSource).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.GetManualBackupFileList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetManualBackupFileList`: OperationResponseGridVOBackupFileInfoOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.GetManualBackupFileList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetManualBackupFileListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]
 **sortsBackupTime** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **filtersBackupServerSource** | **string** | Filter query parameters, support field backupServerSource. 0: File Server; 1: Cloud Server (Cloud Based Controller only); 2: Local Disk (Local Controller only); 3: Cloud Backup (Local Controller only). Use &#39;,&#39; to split multiple | 
 **searchKey** | **string** | Fuzzy query parameters, support field fileName | 

### Return type

[**OperationResponseGridVOBackupFileInfoOpenApiVO**](OperationResponseGridVOBackupFileInfoOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetRestoreResult

> OperationResponseRestoreResultVO GetRestoreResult(ctx, omadacId).Execute()

Get controller restore result



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.GetRestoreResult(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.GetRestoreResult``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetRestoreResult`: OperationResponseRestoreResultVO
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.GetRestoreResult`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetRestoreResultRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseRestoreResultVO**](OperationResponseRestoreResultVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetScheduledBackupFileList

> OperationResponseGridVOBackupFileInfoOpenApiVO GetScheduledBackupFileList(ctx, omadacId).Page(page).PageSize(pageSize).SortsBackupTime(sortsBackupTime).FiltersBackupServerSource(filtersBackupServerSource).SearchKey(searchKey).Execute()

Get scheduled backup file list of controller level



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)
	sortsBackupTime := "sortsBackupTime_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	filtersBackupServerSource := "filtersBackupServerSource_example" // string | Filter query parameters, support field backupServerSource. 0: File Server; 1: Cloud Server (Cloud Based Controller only); 2: Local Disk (Local Controller only); 3: Cloud Backup (Local Controller only). Use ',' to split multiple (optional)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field fileName (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.GetScheduledBackupFileList(context.Background(), omadacId).Page(page).PageSize(pageSize).SortsBackupTime(sortsBackupTime).FiltersBackupServerSource(filtersBackupServerSource).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.GetScheduledBackupFileList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetScheduledBackupFileList`: OperationResponseGridVOBackupFileInfoOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.GetScheduledBackupFileList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetScheduledBackupFileListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]
 **sortsBackupTime** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **filtersBackupServerSource** | **string** | Filter query parameters, support field backupServerSource. 0: File Server; 1: Cloud Server (Cloud Based Controller only); 2: Local Disk (Local Controller only); 3: Cloud Backup (Local Controller only). Use &#39;,&#39; to split multiple | 
 **searchKey** | **string** | Fuzzy query parameters, support field fileName | 

### Return type

[**OperationResponseGridVOBackupFileInfoOpenApiVO**](OperationResponseGridVOBackupFileInfoOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSelfServerFileList

> OperationResponseBackupFileListVO GetSelfServerFileList(ctx, omadacId).Execute()

Get controller backup file list in self server



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.GetSelfServerFileList(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.GetSelfServerFileList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSelfServerFileList`: OperationResponseBackupFileListVO
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.GetSelfServerFileList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSelfServerFileListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseBackupFileListVO**](OperationResponseBackupFileListVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSelfServerSiteFileList

> OperationResponseBackupFileListVO GetSelfServerSiteFileList(ctx, omadacId, siteId).Execute()

Get site backup file list in self server



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.GetSelfServerSiteFileList(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.GetSelfServerSiteFileList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSelfServerSiteFileList`: OperationResponseBackupFileListVO
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.GetSelfServerSiteFileList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSelfServerSiteFileListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseBackupFileListVO**](OperationResponseBackupFileListVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSiteBackupResult

> OperationResponseBackupResultOpenApiVO GetSiteBackupResult(ctx, omadacId, siteId).Execute()

Get site backup result



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.GetSiteBackupResult(context.Background(), omadacId, siteId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.GetSiteBackupResult``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSiteBackupResult`: OperationResponseBackupResultOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.GetSiteBackupResult`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSiteBackupResultRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



### Return type

[**OperationResponseBackupResultOpenApiVO**](OperationResponseBackupResultOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## GetSiteManualBackupFileList

> OperationResponseGridVOBackupFileInfoOpenApiVO GetSiteManualBackupFileList(ctx, omadacId, siteId).Page(page).PageSize(pageSize).SortsBackupTime(sortsBackupTime).FiltersBackupServerSource(filtersBackupServerSource).SearchKey(searchKey).Execute()

Get manual backup file list of site level



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	page := int32(56) // int32 | Start page number. Start from 1. Defaults to 1. (optional) (default to 1)
	pageSize := int32(56) // int32 | Number of entries per page. It should be within the range of 1–100. Defaults to 20. (optional) (default to 20)
	sortsBackupTime := "sortsBackupTime_example" // string | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect (optional)
	filtersBackupServerSource := "filtersBackupServerSource_example" // string | Filter query parameters, support field backupServerSource. 0: File Server; 1: Cloud Server (Cloud Based Controller only); 2: Local Disk (Local Controller only). Use ',' to split multiple (optional)
	searchKey := "searchKey_example" // string | Fuzzy query parameters, support field fileName (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.GetSiteManualBackupFileList(context.Background(), omadacId, siteId).Page(page).PageSize(pageSize).SortsBackupTime(sortsBackupTime).FiltersBackupServerSource(filtersBackupServerSource).SearchKey(searchKey).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.GetSiteManualBackupFileList``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `GetSiteManualBackupFileList`: OperationResponseGridVOBackupFileInfoOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.GetSiteManualBackupFileList`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiGetSiteManualBackupFileListRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **page** | **int32** | Start page number. Start from 1. Defaults to 1. | [default to 1]
 **pageSize** | **int32** | Number of entries per page. It should be within the range of 1–100. Defaults to 20. | [default to 20]
 **sortsBackupTime** | **string** | Sort parameter may be one of asc or desc. Optional parameter. If it is not carried, it means it is not sorted by this field. When there are more than one, the first one takes effect | 
 **filtersBackupServerSource** | **string** | Filter query parameters, support field backupServerSource. 0: File Server; 1: Cloud Server (Cloud Based Controller only); 2: Local Disk (Local Controller only). Use &#39;,&#39; to split multiple | 
 **searchKey** | **string** | Fuzzy query parameters, support field fileName | 

### Return type

[**OperationResponseGridVOBackupFileInfoOpenApiVO**](OperationResponseGridVOBackupFileInfoOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## ListCloudBackups

> OperationResponseCloudBackupFileListOpenApiVO ListCloudBackups(ctx, omadacId).Execute()

List cloud backups



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.ListCloudBackups(context.Background(), omadacId).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.ListCloudBackups``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `ListCloudBackups`: OperationResponseCloudBackupFileListOpenApiVO
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.ListCloudBackups`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiListCloudBackupsRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


### Return type

[**OperationResponseCloudBackupFileListOpenApiVO**](OperationResponseCloudBackupFileListOpenApiVO.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RestoreBackupFile

> OperationResponseWithoutResult RestoreBackupFile(ctx, omadacId).BackupFileRestoreOpenApiVO(backupFileRestoreOpenApiVO).Execute()

Restore backup file



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	backupFileRestoreOpenApiVO := *openapiclient.NewBackupFileRestoreOpenApiVO(int32(123), false, false) // BackupFileRestoreOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.RestoreBackupFile(context.Background(), omadacId).BackupFileRestoreOpenApiVO(backupFileRestoreOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.RestoreBackupFile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RestoreBackupFile`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.RestoreBackupFile`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiRestoreBackupFileRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **backupFileRestoreOpenApiVO** | [**BackupFileRestoreOpenApiVO**](BackupFileRestoreOpenApiVO.md) |  | 

### Return type

[**OperationResponseWithoutResult**](OperationResponseWithoutResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RestoreFileServer

> OperationResponseWithoutResult RestoreFileServer(ctx, omadacId).FileServerGlobalRestoreVO(fileServerGlobalRestoreVO).Execute()

Restore controller config from file server



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	fileServerGlobalRestoreVO := *openapiclient.NewFileServerGlobalRestoreVO("FilePath_example", *openapiclient.NewFileServerOpenApiVO("Hostname_example", int32(123), "Protocol_example"), false) // FileServerGlobalRestoreVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.RestoreFileServer(context.Background(), omadacId).FileServerGlobalRestoreVO(fileServerGlobalRestoreVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.RestoreFileServer``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RestoreFileServer`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.RestoreFileServer`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiRestoreFileServerRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **fileServerGlobalRestoreVO** | [**FileServerGlobalRestoreVO**](FileServerGlobalRestoreVO.md) |  | 

### Return type

[**OperationResponseWithoutResult**](OperationResponseWithoutResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RestoreLocalDiskBackupFile

> OperationResponseWithoutResult RestoreLocalDiskBackupFile(ctx, omadacId).LocalBackupRestoreOpenApiVO(localBackupRestoreOpenApiVO).Execute()

Restore controller config from local disk



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	localBackupRestoreOpenApiVO := *openapiclient.NewLocalBackupRestoreOpenApiVO("FileLocation_example", "FileName_example") // LocalBackupRestoreOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.RestoreLocalDiskBackupFile(context.Background(), omadacId).LocalBackupRestoreOpenApiVO(localBackupRestoreOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.RestoreLocalDiskBackupFile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RestoreLocalDiskBackupFile`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.RestoreLocalDiskBackupFile`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiRestoreLocalDiskBackupFileRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **localBackupRestoreOpenApiVO** | [**LocalBackupRestoreOpenApiVO**](LocalBackupRestoreOpenApiVO.md) |  | 

### Return type

[**OperationResponseWithoutResult**](OperationResponseWithoutResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RestoreSiteBackupFile

> OperationResponseWithoutResult RestoreSiteBackupFile(ctx, omadacId, siteId).BackupFileRestoreOpenApiVO(backupFileRestoreOpenApiVO).Execute()

Restore backup file of site



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	siteId := "siteId_example" // string | Site ID
	backupFileRestoreOpenApiVO := *openapiclient.NewBackupFileRestoreOpenApiVO(int32(123), false, false) // BackupFileRestoreOpenApiVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.RestoreSiteBackupFile(context.Background(), omadacId, siteId).BackupFileRestoreOpenApiVO(backupFileRestoreOpenApiVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.RestoreSiteBackupFile``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RestoreSiteBackupFile`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.RestoreSiteBackupFile`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 
**siteId** | **string** | Site ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiRestoreSiteBackupFileRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **backupFileRestoreOpenApiVO** | [**BackupFileRestoreOpenApiVO**](BackupFileRestoreOpenApiVO.md) |  | 

### Return type

[**OperationResponseWithoutResult**](OperationResponseWithoutResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RestoreSitesFileServer

> OperationResponseWithoutResult RestoreSitesFileServer(ctx, omadacId).BatchSiteFileServerRestoreVO(batchSiteFileServerRestoreVO).Execute()

Restore multi sites config from file server



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	batchSiteFileServerRestoreVO := *openapiclient.NewBatchSiteFileServerRestoreVO(*openapiclient.NewFileServerOpenApiVO("Hostname_example", int32(123), "Protocol_example"), []openapiclient.FileServerSiteRestoreVO{*openapiclient.NewFileServerSiteRestoreVO("FilePath_example", "SiteId_example")}) // BatchSiteFileServerRestoreVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.RestoreSitesFileServer(context.Background(), omadacId).BatchSiteFileServerRestoreVO(batchSiteFileServerRestoreVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.RestoreSitesFileServer``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RestoreSitesFileServer`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.RestoreSitesFileServer`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiRestoreSitesFileServerRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **batchSiteFileServerRestoreVO** | [**BatchSiteFileServerRestoreVO**](BatchSiteFileServerRestoreVO.md) |  | 

### Return type

[**OperationResponseWithoutResult**](OperationResponseWithoutResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## RestoreSitesSelfServer

> OperationResponseWithoutResult RestoreSitesSelfServer(ctx, omadacId).BatchSiteSelfRestoreVO(batchSiteSelfRestoreVO).Execute()

Restore multi sites config from self server



### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/Tohaker/omada-go-sdk/omada"
)

func main() {
	omadacId := "omadacId_example" // string | Omada ID
	batchSiteSelfRestoreVO := *openapiclient.NewBatchSiteSelfRestoreVO([]openapiclient.SelfSiteRestoreVO{*openapiclient.NewSelfSiteRestoreVO("FileName_example", "SiteId_example")}) // BatchSiteSelfRestoreVO | 

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.BackupAndRestoreAPI.RestoreSitesSelfServer(context.Background(), omadacId).BatchSiteSelfRestoreVO(batchSiteSelfRestoreVO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `BackupAndRestoreAPI.RestoreSitesSelfServer``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `RestoreSitesSelfServer`: OperationResponseWithoutResult
	fmt.Fprintf(os.Stdout, "Response from `BackupAndRestoreAPI.RestoreSitesSelfServer`: %v\n", resp)
}
```

### Path Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
**ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
**omadacId** | **string** | Omada ID | 

### Other Parameters

Other parameters are passed through a pointer to a apiRestoreSitesSelfServerRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **batchSiteSelfRestoreVO** | [**BatchSiteSelfRestoreVO**](BatchSiteSelfRestoreVO.md) |  | 

### Return type

[**OperationResponseWithoutResult**](OperationResponseWithoutResult.md)

### Authorization

[AccessToken](../README.md#accesstoken)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: */*

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

