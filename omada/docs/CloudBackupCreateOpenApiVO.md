# CloudBackupCreateOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RetainAuthRecord** | Pointer to **bool** | Whether need retain authentication records. | [optional] 
**RetainFirmwareLog** | Pointer to **bool** | Whether need retain firmware upgrade logs. | [optional] 
**RetainSetting** | Pointer to **bool** | Whether retain setting when backup. | [optional] 
**RetainUser** | Pointer to **bool** | Whether need retain user info. | [optional] 
**Retention** | Pointer to **int32** | Retention setting for data, values are as follows: -1 retention settings only, 0 backup all data, only for software controller, 7 retention backup data for 7 days, 30 retention backup data for 30 days, 60 retention backup data for 60 days, 90 retention backup data for 90 days, 180 retention backup data for 180 days, 365 retention backup data for 365 days | [optional] 
**RollDelete** | Pointer to **bool** | Whether to delete the oldest manual cloud backup and continue when the manual backup count limit has been reached. Ignored when the limit has not been reached. | [optional] 

## Methods

### NewCloudBackupCreateOpenApiVO

`func NewCloudBackupCreateOpenApiVO() *CloudBackupCreateOpenApiVO`

NewCloudBackupCreateOpenApiVO instantiates a new CloudBackupCreateOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudBackupCreateOpenApiVOWithDefaults

`func NewCloudBackupCreateOpenApiVOWithDefaults() *CloudBackupCreateOpenApiVO`

NewCloudBackupCreateOpenApiVOWithDefaults instantiates a new CloudBackupCreateOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRetainAuthRecord

`func (o *CloudBackupCreateOpenApiVO) GetRetainAuthRecord() bool`

GetRetainAuthRecord returns the RetainAuthRecord field if non-nil, zero value otherwise.

### GetRetainAuthRecordOk

`func (o *CloudBackupCreateOpenApiVO) GetRetainAuthRecordOk() (*bool, bool)`

GetRetainAuthRecordOk returns a tuple with the RetainAuthRecord field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRetainAuthRecord

`func (o *CloudBackupCreateOpenApiVO) SetRetainAuthRecord(v bool)`

SetRetainAuthRecord sets RetainAuthRecord field to given value.

### HasRetainAuthRecord

`func (o *CloudBackupCreateOpenApiVO) HasRetainAuthRecord() bool`

HasRetainAuthRecord returns a boolean if a field has been set.

### GetRetainFirmwareLog

`func (o *CloudBackupCreateOpenApiVO) GetRetainFirmwareLog() bool`

GetRetainFirmwareLog returns the RetainFirmwareLog field if non-nil, zero value otherwise.

### GetRetainFirmwareLogOk

`func (o *CloudBackupCreateOpenApiVO) GetRetainFirmwareLogOk() (*bool, bool)`

GetRetainFirmwareLogOk returns a tuple with the RetainFirmwareLog field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRetainFirmwareLog

`func (o *CloudBackupCreateOpenApiVO) SetRetainFirmwareLog(v bool)`

SetRetainFirmwareLog sets RetainFirmwareLog field to given value.

### HasRetainFirmwareLog

`func (o *CloudBackupCreateOpenApiVO) HasRetainFirmwareLog() bool`

HasRetainFirmwareLog returns a boolean if a field has been set.

### GetRetainSetting

`func (o *CloudBackupCreateOpenApiVO) GetRetainSetting() bool`

GetRetainSetting returns the RetainSetting field if non-nil, zero value otherwise.

### GetRetainSettingOk

`func (o *CloudBackupCreateOpenApiVO) GetRetainSettingOk() (*bool, bool)`

GetRetainSettingOk returns a tuple with the RetainSetting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRetainSetting

`func (o *CloudBackupCreateOpenApiVO) SetRetainSetting(v bool)`

SetRetainSetting sets RetainSetting field to given value.

### HasRetainSetting

`func (o *CloudBackupCreateOpenApiVO) HasRetainSetting() bool`

HasRetainSetting returns a boolean if a field has been set.

### GetRetainUser

`func (o *CloudBackupCreateOpenApiVO) GetRetainUser() bool`

GetRetainUser returns the RetainUser field if non-nil, zero value otherwise.

### GetRetainUserOk

`func (o *CloudBackupCreateOpenApiVO) GetRetainUserOk() (*bool, bool)`

GetRetainUserOk returns a tuple with the RetainUser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRetainUser

`func (o *CloudBackupCreateOpenApiVO) SetRetainUser(v bool)`

SetRetainUser sets RetainUser field to given value.

### HasRetainUser

`func (o *CloudBackupCreateOpenApiVO) HasRetainUser() bool`

HasRetainUser returns a boolean if a field has been set.

### GetRetention

`func (o *CloudBackupCreateOpenApiVO) GetRetention() int32`

GetRetention returns the Retention field if non-nil, zero value otherwise.

### GetRetentionOk

`func (o *CloudBackupCreateOpenApiVO) GetRetentionOk() (*int32, bool)`

GetRetentionOk returns a tuple with the Retention field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRetention

`func (o *CloudBackupCreateOpenApiVO) SetRetention(v int32)`

SetRetention sets Retention field to given value.

### HasRetention

`func (o *CloudBackupCreateOpenApiVO) HasRetention() bool`

HasRetention returns a boolean if a field has been set.

### GetRollDelete

`func (o *CloudBackupCreateOpenApiVO) GetRollDelete() bool`

GetRollDelete returns the RollDelete field if non-nil, zero value otherwise.

### GetRollDeleteOk

`func (o *CloudBackupCreateOpenApiVO) GetRollDeleteOk() (*bool, bool)`

GetRollDeleteOk returns a tuple with the RollDelete field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRollDelete

`func (o *CloudBackupCreateOpenApiVO) SetRollDelete(v bool)`

SetRollDelete sets RollDelete field to given value.

### HasRollDelete

`func (o *CloudBackupCreateOpenApiVO) HasRollDelete() bool`

HasRollDelete returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


