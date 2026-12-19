# BackupResultOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BackupType** | Pointer to **string** | Backup type should be a value as follows: backup 、autobackup、support | [optional] 
**Percent** | Pointer to **int32** | Backup percent. | [optional] 
**Status** | Pointer to **int32** | Backup status should be a value as follows: 0: finished or init; 1: backup running. | [optional] 

## Methods

### NewBackupResultOpenApiVO

`func NewBackupResultOpenApiVO() *BackupResultOpenApiVO`

NewBackupResultOpenApiVO instantiates a new BackupResultOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBackupResultOpenApiVOWithDefaults

`func NewBackupResultOpenApiVOWithDefaults() *BackupResultOpenApiVO`

NewBackupResultOpenApiVOWithDefaults instantiates a new BackupResultOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBackupType

`func (o *BackupResultOpenApiVO) GetBackupType() string`

GetBackupType returns the BackupType field if non-nil, zero value otherwise.

### GetBackupTypeOk

`func (o *BackupResultOpenApiVO) GetBackupTypeOk() (*string, bool)`

GetBackupTypeOk returns a tuple with the BackupType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBackupType

`func (o *BackupResultOpenApiVO) SetBackupType(v string)`

SetBackupType sets BackupType field to given value.

### HasBackupType

`func (o *BackupResultOpenApiVO) HasBackupType() bool`

HasBackupType returns a boolean if a field has been set.

### GetPercent

`func (o *BackupResultOpenApiVO) GetPercent() int32`

GetPercent returns the Percent field if non-nil, zero value otherwise.

### GetPercentOk

`func (o *BackupResultOpenApiVO) GetPercentOk() (*int32, bool)`

GetPercentOk returns a tuple with the Percent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPercent

`func (o *BackupResultOpenApiVO) SetPercent(v int32)`

SetPercent sets Percent field to given value.

### HasPercent

`func (o *BackupResultOpenApiVO) HasPercent() bool`

HasPercent returns a boolean if a field has been set.

### GetStatus

`func (o *BackupResultOpenApiVO) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *BackupResultOpenApiVO) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *BackupResultOpenApiVO) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *BackupResultOpenApiVO) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


