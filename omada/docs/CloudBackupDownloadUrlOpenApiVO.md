# CloudBackupDownloadUrlOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DownloadUrl** | Pointer to **string** | Pre-signed S3 download url, valid for a limited time. Download it immediately. | [optional] 
**FileName** | Pointer to **string** | Backup file name | [optional] 

## Methods

### NewCloudBackupDownloadUrlOpenApiVO

`func NewCloudBackupDownloadUrlOpenApiVO() *CloudBackupDownloadUrlOpenApiVO`

NewCloudBackupDownloadUrlOpenApiVO instantiates a new CloudBackupDownloadUrlOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudBackupDownloadUrlOpenApiVOWithDefaults

`func NewCloudBackupDownloadUrlOpenApiVOWithDefaults() *CloudBackupDownloadUrlOpenApiVO`

NewCloudBackupDownloadUrlOpenApiVOWithDefaults instantiates a new CloudBackupDownloadUrlOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDownloadUrl

`func (o *CloudBackupDownloadUrlOpenApiVO) GetDownloadUrl() string`

GetDownloadUrl returns the DownloadUrl field if non-nil, zero value otherwise.

### GetDownloadUrlOk

`func (o *CloudBackupDownloadUrlOpenApiVO) GetDownloadUrlOk() (*string, bool)`

GetDownloadUrlOk returns a tuple with the DownloadUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownloadUrl

`func (o *CloudBackupDownloadUrlOpenApiVO) SetDownloadUrl(v string)`

SetDownloadUrl sets DownloadUrl field to given value.

### HasDownloadUrl

`func (o *CloudBackupDownloadUrlOpenApiVO) HasDownloadUrl() bool`

HasDownloadUrl returns a boolean if a field has been set.

### GetFileName

`func (o *CloudBackupDownloadUrlOpenApiVO) GetFileName() string`

GetFileName returns the FileName field if non-nil, zero value otherwise.

### GetFileNameOk

`func (o *CloudBackupDownloadUrlOpenApiVO) GetFileNameOk() (*string, bool)`

GetFileNameOk returns a tuple with the FileName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileName

`func (o *CloudBackupDownloadUrlOpenApiVO) SetFileName(v string)`

SetFileName sets FileName field to given value.

### HasFileName

`func (o *CloudBackupDownloadUrlOpenApiVO) HasFileName() bool`

HasFileName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


