# LocalBackupRestoreOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FileLocation** | **string** | File location | 
**FileName** | **string** | File name | 
**SkipConfirm** | Pointer to **bool** | Whether to skip whitelist confirmation. | [optional] 
**SkipDevice** | Pointer to **bool** | Whether to skip importing devices. | [optional] 

## Methods

### NewLocalBackupRestoreOpenApiVO

`func NewLocalBackupRestoreOpenApiVO(fileLocation string, fileName string, ) *LocalBackupRestoreOpenApiVO`

NewLocalBackupRestoreOpenApiVO instantiates a new LocalBackupRestoreOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLocalBackupRestoreOpenApiVOWithDefaults

`func NewLocalBackupRestoreOpenApiVOWithDefaults() *LocalBackupRestoreOpenApiVO`

NewLocalBackupRestoreOpenApiVOWithDefaults instantiates a new LocalBackupRestoreOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFileLocation

`func (o *LocalBackupRestoreOpenApiVO) GetFileLocation() string`

GetFileLocation returns the FileLocation field if non-nil, zero value otherwise.

### GetFileLocationOk

`func (o *LocalBackupRestoreOpenApiVO) GetFileLocationOk() (*string, bool)`

GetFileLocationOk returns a tuple with the FileLocation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileLocation

`func (o *LocalBackupRestoreOpenApiVO) SetFileLocation(v string)`

SetFileLocation sets FileLocation field to given value.


### GetFileName

`func (o *LocalBackupRestoreOpenApiVO) GetFileName() string`

GetFileName returns the FileName field if non-nil, zero value otherwise.

### GetFileNameOk

`func (o *LocalBackupRestoreOpenApiVO) GetFileNameOk() (*string, bool)`

GetFileNameOk returns a tuple with the FileName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFileName

`func (o *LocalBackupRestoreOpenApiVO) SetFileName(v string)`

SetFileName sets FileName field to given value.


### GetSkipConfirm

`func (o *LocalBackupRestoreOpenApiVO) GetSkipConfirm() bool`

GetSkipConfirm returns the SkipConfirm field if non-nil, zero value otherwise.

### GetSkipConfirmOk

`func (o *LocalBackupRestoreOpenApiVO) GetSkipConfirmOk() (*bool, bool)`

GetSkipConfirmOk returns a tuple with the SkipConfirm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipConfirm

`func (o *LocalBackupRestoreOpenApiVO) SetSkipConfirm(v bool)`

SetSkipConfirm sets SkipConfirm field to given value.

### HasSkipConfirm

`func (o *LocalBackupRestoreOpenApiVO) HasSkipConfirm() bool`

HasSkipConfirm returns a boolean if a field has been set.

### GetSkipDevice

`func (o *LocalBackupRestoreOpenApiVO) GetSkipDevice() bool`

GetSkipDevice returns the SkipDevice field if non-nil, zero value otherwise.

### GetSkipDeviceOk

`func (o *LocalBackupRestoreOpenApiVO) GetSkipDeviceOk() (*bool, bool)`

GetSkipDeviceOk returns a tuple with the SkipDevice field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipDevice

`func (o *LocalBackupRestoreOpenApiVO) SetSkipDevice(v bool)`

SetSkipDevice sets SkipDevice field to given value.

### HasSkipDevice

`func (o *LocalBackupRestoreOpenApiVO) HasSkipDevice() bool`

HasSkipDevice returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


