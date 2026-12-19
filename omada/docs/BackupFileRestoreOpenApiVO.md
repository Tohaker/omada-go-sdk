# BackupFileRestoreOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BackupServerSource** | **int32** | file backup source: 0 for File Server, 1 for Cloud Server (Cloud Based Controller only), 2 for Local Disk (Local Controller only), 3 for Cloud Backup (Local Controller only) | 
**BackupSource** | Pointer to **int32** | file backup generate source: 0 for Manual, 1 for Scheduler | [optional] 
**CloudSourceRequest** | Pointer to [**BackupCloudServerOpenApiVO**](BackupCloudServerOpenApiVO.md) | cloud server backup information, required when backupSource is 3 | [optional] 
**FileSourceRequest** | Pointer to [**BackupFileServerOpenApiVO**](BackupFileServerOpenApiVO.md) | file server backup information, required when backupSource is 0 | [optional] 
**SelfSourceRequest** | Pointer to [**BackupSelfServerOpenApiVO**](BackupSelfServerOpenApiVO.md) | self server backup information, required when backupSource is 1, 2 | [optional] 
**SkipConfirm** | **bool** | Whether to skip whitelist confirmation for CBC scenarios. | 
**SkipDevice** | **bool** | Whether skip import devices. | 

## Methods

### NewBackupFileRestoreOpenApiVO

`func NewBackupFileRestoreOpenApiVO(backupServerSource int32, skipConfirm bool, skipDevice bool, ) *BackupFileRestoreOpenApiVO`

NewBackupFileRestoreOpenApiVO instantiates a new BackupFileRestoreOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBackupFileRestoreOpenApiVOWithDefaults

`func NewBackupFileRestoreOpenApiVOWithDefaults() *BackupFileRestoreOpenApiVO`

NewBackupFileRestoreOpenApiVOWithDefaults instantiates a new BackupFileRestoreOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBackupServerSource

`func (o *BackupFileRestoreOpenApiVO) GetBackupServerSource() int32`

GetBackupServerSource returns the BackupServerSource field if non-nil, zero value otherwise.

### GetBackupServerSourceOk

`func (o *BackupFileRestoreOpenApiVO) GetBackupServerSourceOk() (*int32, bool)`

GetBackupServerSourceOk returns a tuple with the BackupServerSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackupServerSource

`func (o *BackupFileRestoreOpenApiVO) SetBackupServerSource(v int32)`

SetBackupServerSource sets BackupServerSource field to given value.


### GetBackupSource

`func (o *BackupFileRestoreOpenApiVO) GetBackupSource() int32`

GetBackupSource returns the BackupSource field if non-nil, zero value otherwise.

### GetBackupSourceOk

`func (o *BackupFileRestoreOpenApiVO) GetBackupSourceOk() (*int32, bool)`

GetBackupSourceOk returns a tuple with the BackupSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackupSource

`func (o *BackupFileRestoreOpenApiVO) SetBackupSource(v int32)`

SetBackupSource sets BackupSource field to given value.

### HasBackupSource

`func (o *BackupFileRestoreOpenApiVO) HasBackupSource() bool`

HasBackupSource returns a boolean if a field has been set.

### GetCloudSourceRequest

`func (o *BackupFileRestoreOpenApiVO) GetCloudSourceRequest() BackupCloudServerOpenApiVO`

GetCloudSourceRequest returns the CloudSourceRequest field if non-nil, zero value otherwise.

### GetCloudSourceRequestOk

`func (o *BackupFileRestoreOpenApiVO) GetCloudSourceRequestOk() (*BackupCloudServerOpenApiVO, bool)`

GetCloudSourceRequestOk returns a tuple with the CloudSourceRequest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudSourceRequest

`func (o *BackupFileRestoreOpenApiVO) SetCloudSourceRequest(v BackupCloudServerOpenApiVO)`

SetCloudSourceRequest sets CloudSourceRequest field to given value.

### HasCloudSourceRequest

`func (o *BackupFileRestoreOpenApiVO) HasCloudSourceRequest() bool`

HasCloudSourceRequest returns a boolean if a field has been set.

### GetFileSourceRequest

`func (o *BackupFileRestoreOpenApiVO) GetFileSourceRequest() BackupFileServerOpenApiVO`

GetFileSourceRequest returns the FileSourceRequest field if non-nil, zero value otherwise.

### GetFileSourceRequestOk

`func (o *BackupFileRestoreOpenApiVO) GetFileSourceRequestOk() (*BackupFileServerOpenApiVO, bool)`

GetFileSourceRequestOk returns a tuple with the FileSourceRequest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileSourceRequest

`func (o *BackupFileRestoreOpenApiVO) SetFileSourceRequest(v BackupFileServerOpenApiVO)`

SetFileSourceRequest sets FileSourceRequest field to given value.

### HasFileSourceRequest

`func (o *BackupFileRestoreOpenApiVO) HasFileSourceRequest() bool`

HasFileSourceRequest returns a boolean if a field has been set.

### GetSelfSourceRequest

`func (o *BackupFileRestoreOpenApiVO) GetSelfSourceRequest() BackupSelfServerOpenApiVO`

GetSelfSourceRequest returns the SelfSourceRequest field if non-nil, zero value otherwise.

### GetSelfSourceRequestOk

`func (o *BackupFileRestoreOpenApiVO) GetSelfSourceRequestOk() (*BackupSelfServerOpenApiVO, bool)`

GetSelfSourceRequestOk returns a tuple with the SelfSourceRequest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelfSourceRequest

`func (o *BackupFileRestoreOpenApiVO) SetSelfSourceRequest(v BackupSelfServerOpenApiVO)`

SetSelfSourceRequest sets SelfSourceRequest field to given value.

### HasSelfSourceRequest

`func (o *BackupFileRestoreOpenApiVO) HasSelfSourceRequest() bool`

HasSelfSourceRequest returns a boolean if a field has been set.

### GetSkipConfirm

`func (o *BackupFileRestoreOpenApiVO) GetSkipConfirm() bool`

GetSkipConfirm returns the SkipConfirm field if non-nil, zero value otherwise.

### GetSkipConfirmOk

`func (o *BackupFileRestoreOpenApiVO) GetSkipConfirmOk() (*bool, bool)`

GetSkipConfirmOk returns a tuple with the SkipConfirm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipConfirm

`func (o *BackupFileRestoreOpenApiVO) SetSkipConfirm(v bool)`

SetSkipConfirm sets SkipConfirm field to given value.


### GetSkipDevice

`func (o *BackupFileRestoreOpenApiVO) GetSkipDevice() bool`

GetSkipDevice returns the SkipDevice field if non-nil, zero value otherwise.

### GetSkipDeviceOk

`func (o *BackupFileRestoreOpenApiVO) GetSkipDeviceOk() (*bool, bool)`

GetSkipDeviceOk returns a tuple with the SkipDevice field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipDevice

`func (o *BackupFileRestoreOpenApiVO) SetSkipDevice(v bool)`

SetSkipDevice sets SkipDevice field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


