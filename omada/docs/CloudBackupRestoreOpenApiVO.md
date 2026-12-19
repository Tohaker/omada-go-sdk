# CloudBackupRestoreOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BackupId** | **string** | The ID of the backup file. | 
**SkipConfirm** | **bool** | Whether to skip whitelist confirmation for CBC scenarios. | 
**SkipDevice** | **bool** | Whether skip import devices. | 

## Methods

### NewCloudBackupRestoreOpenApiVO

`func NewCloudBackupRestoreOpenApiVO(backupId string, skipConfirm bool, skipDevice bool, ) *CloudBackupRestoreOpenApiVO`

NewCloudBackupRestoreOpenApiVO instantiates a new CloudBackupRestoreOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudBackupRestoreOpenApiVOWithDefaults

`func NewCloudBackupRestoreOpenApiVOWithDefaults() *CloudBackupRestoreOpenApiVO`

NewCloudBackupRestoreOpenApiVOWithDefaults instantiates a new CloudBackupRestoreOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBackupId

`func (o *CloudBackupRestoreOpenApiVO) GetBackupId() string`

GetBackupId returns the BackupId field if non-nil, zero value otherwise.

### GetBackupIdOk

`func (o *CloudBackupRestoreOpenApiVO) GetBackupIdOk() (*string, bool)`

GetBackupIdOk returns a tuple with the BackupId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackupId

`func (o *CloudBackupRestoreOpenApiVO) SetBackupId(v string)`

SetBackupId sets BackupId field to given value.


### GetSkipConfirm

`func (o *CloudBackupRestoreOpenApiVO) GetSkipConfirm() bool`

GetSkipConfirm returns the SkipConfirm field if non-nil, zero value otherwise.

### GetSkipConfirmOk

`func (o *CloudBackupRestoreOpenApiVO) GetSkipConfirmOk() (*bool, bool)`

GetSkipConfirmOk returns a tuple with the SkipConfirm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipConfirm

`func (o *CloudBackupRestoreOpenApiVO) SetSkipConfirm(v bool)`

SetSkipConfirm sets SkipConfirm field to given value.


### GetSkipDevice

`func (o *CloudBackupRestoreOpenApiVO) GetSkipDevice() bool`

GetSkipDevice returns the SkipDevice field if non-nil, zero value otherwise.

### GetSkipDeviceOk

`func (o *CloudBackupRestoreOpenApiVO) GetSkipDeviceOk() (*bool, bool)`

GetSkipDeviceOk returns a tuple with the SkipDevice field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSkipDevice

`func (o *CloudBackupRestoreOpenApiVO) SetSkipDevice(v bool)`

SetSkipDevice sets SkipDevice field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


