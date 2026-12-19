# UpgradeSettingEmailReminder

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Enable** | **bool** | Email Reminder switch status. true: enabled; false: disabled. Required. | 
**ExistEmail** | Pointer to **bool** | Whether email of current user exists. true: exist; false: not exist. | [optional] 

## Methods

### NewUpgradeSettingEmailReminder

`func NewUpgradeSettingEmailReminder(enable bool, ) *UpgradeSettingEmailReminder`

NewUpgradeSettingEmailReminder instantiates a new UpgradeSettingEmailReminder object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpgradeSettingEmailReminderWithDefaults

`func NewUpgradeSettingEmailReminderWithDefaults() *UpgradeSettingEmailReminder`

NewUpgradeSettingEmailReminderWithDefaults instantiates a new UpgradeSettingEmailReminder object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnable

`func (o *UpgradeSettingEmailReminder) GetEnable() bool`

GetEnable returns the Enable field if non-nil, zero value otherwise.

### GetEnableOk

`func (o *UpgradeSettingEmailReminder) GetEnableOk() (*bool, bool)`

GetEnableOk returns a tuple with the Enable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnable

`func (o *UpgradeSettingEmailReminder) SetEnable(v bool)`

SetEnable sets Enable field to given value.


### GetExistEmail

`func (o *UpgradeSettingEmailReminder) GetExistEmail() bool`

GetExistEmail returns the ExistEmail field if non-nil, zero value otherwise.

### GetExistEmailOk

`func (o *UpgradeSettingEmailReminder) GetExistEmailOk() (*bool, bool)`

GetExistEmailOk returns a tuple with the ExistEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExistEmail

`func (o *UpgradeSettingEmailReminder) SetExistEmail(v bool)`

SetExistEmail sets ExistEmail field to given value.

### HasExistEmail

`func (o *UpgradeSettingEmailReminder) HasExistEmail() bool`

HasExistEmail returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


