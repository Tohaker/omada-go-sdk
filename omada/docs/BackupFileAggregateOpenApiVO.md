# BackupFileAggregateOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BackupServerSource** | **int32** | file backup source: 0 for File Server, 1 for Cloud Server (Cloud Based Controller only), 2 for Local Disk (Local Controller only), 3 for Cloud Backup (Local Controller only) | 
**CloudSourceRequest** | Pointer to [**BackupCloudServerOpenApiVO**](BackupCloudServerOpenApiVO.md) | cloud server backup information, required when backupSource is 3 | [optional] 
**FileSourceRequest** | Pointer to [**BackupFileServerOpenApiVO**](BackupFileServerOpenApiVO.md) | file server backup information, required when backupSource is 0 | [optional] 
**SelfSourceRequest** | Pointer to [**BackupSelfServerOpenApiVO**](BackupSelfServerOpenApiVO.md) | self server backup information, required when backupSource is 1, 2 | [optional] 

## Methods

### NewBackupFileAggregateOpenApiVO

`func NewBackupFileAggregateOpenApiVO(backupServerSource int32, ) *BackupFileAggregateOpenApiVO`

NewBackupFileAggregateOpenApiVO instantiates a new BackupFileAggregateOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBackupFileAggregateOpenApiVOWithDefaults

`func NewBackupFileAggregateOpenApiVOWithDefaults() *BackupFileAggregateOpenApiVO`

NewBackupFileAggregateOpenApiVOWithDefaults instantiates a new BackupFileAggregateOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBackupServerSource

`func (o *BackupFileAggregateOpenApiVO) GetBackupServerSource() int32`

GetBackupServerSource returns the BackupServerSource field if non-nil, zero value otherwise.

### GetBackupServerSourceOk

`func (o *BackupFileAggregateOpenApiVO) GetBackupServerSourceOk() (*int32, bool)`

GetBackupServerSourceOk returns a tuple with the BackupServerSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackupServerSource

`func (o *BackupFileAggregateOpenApiVO) SetBackupServerSource(v int32)`

SetBackupServerSource sets BackupServerSource field to given value.


### GetCloudSourceRequest

`func (o *BackupFileAggregateOpenApiVO) GetCloudSourceRequest() BackupCloudServerOpenApiVO`

GetCloudSourceRequest returns the CloudSourceRequest field if non-nil, zero value otherwise.

### GetCloudSourceRequestOk

`func (o *BackupFileAggregateOpenApiVO) GetCloudSourceRequestOk() (*BackupCloudServerOpenApiVO, bool)`

GetCloudSourceRequestOk returns a tuple with the CloudSourceRequest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudSourceRequest

`func (o *BackupFileAggregateOpenApiVO) SetCloudSourceRequest(v BackupCloudServerOpenApiVO)`

SetCloudSourceRequest sets CloudSourceRequest field to given value.

### HasCloudSourceRequest

`func (o *BackupFileAggregateOpenApiVO) HasCloudSourceRequest() bool`

HasCloudSourceRequest returns a boolean if a field has been set.

### GetFileSourceRequest

`func (o *BackupFileAggregateOpenApiVO) GetFileSourceRequest() BackupFileServerOpenApiVO`

GetFileSourceRequest returns the FileSourceRequest field if non-nil, zero value otherwise.

### GetFileSourceRequestOk

`func (o *BackupFileAggregateOpenApiVO) GetFileSourceRequestOk() (*BackupFileServerOpenApiVO, bool)`

GetFileSourceRequestOk returns a tuple with the FileSourceRequest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileSourceRequest

`func (o *BackupFileAggregateOpenApiVO) SetFileSourceRequest(v BackupFileServerOpenApiVO)`

SetFileSourceRequest sets FileSourceRequest field to given value.

### HasFileSourceRequest

`func (o *BackupFileAggregateOpenApiVO) HasFileSourceRequest() bool`

HasFileSourceRequest returns a boolean if a field has been set.

### GetSelfSourceRequest

`func (o *BackupFileAggregateOpenApiVO) GetSelfSourceRequest() BackupSelfServerOpenApiVO`

GetSelfSourceRequest returns the SelfSourceRequest field if non-nil, zero value otherwise.

### GetSelfSourceRequestOk

`func (o *BackupFileAggregateOpenApiVO) GetSelfSourceRequestOk() (*BackupSelfServerOpenApiVO, bool)`

GetSelfSourceRequestOk returns a tuple with the SelfSourceRequest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelfSourceRequest

`func (o *BackupFileAggregateOpenApiVO) SetSelfSourceRequest(v BackupSelfServerOpenApiVO)`

SetSelfSourceRequest sets SelfSourceRequest field to given value.

### HasSelfSourceRequest

`func (o *BackupFileAggregateOpenApiVO) HasSelfSourceRequest() bool`

HasSelfSourceRequest returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


