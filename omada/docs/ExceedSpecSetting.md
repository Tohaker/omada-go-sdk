# ExceedSpecSetting

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClientHealth** | Pointer to **bool** | Whether to enable the Client Health feature. | [optional] 
**Enabled** | **bool** | Whether to enable the Exceed Spec feature. True to enable, false to disable. | 
**Incident** | Pointer to **bool** | Whether to enable the Incident feature for all sites. | [optional] 
**Wids** | Pointer to **bool** | Whether to enable the WIDS feature for all sites. | [optional] 

## Methods

### NewExceedSpecSetting

`func NewExceedSpecSetting(enabled bool, ) *ExceedSpecSetting`

NewExceedSpecSetting instantiates a new ExceedSpecSetting object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewExceedSpecSettingWithDefaults

`func NewExceedSpecSettingWithDefaults() *ExceedSpecSetting`

NewExceedSpecSettingWithDefaults instantiates a new ExceedSpecSetting object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClientHealth

`func (o *ExceedSpecSetting) GetClientHealth() bool`

GetClientHealth returns the ClientHealth field if non-nil, zero value otherwise.

### GetClientHealthOk

`func (o *ExceedSpecSetting) GetClientHealthOk() (*bool, bool)`

GetClientHealthOk returns a tuple with the ClientHealth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientHealth

`func (o *ExceedSpecSetting) SetClientHealth(v bool)`

SetClientHealth sets ClientHealth field to given value.

### HasClientHealth

`func (o *ExceedSpecSetting) HasClientHealth() bool`

HasClientHealth returns a boolean if a field has been set.

### GetEnabled

`func (o *ExceedSpecSetting) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *ExceedSpecSetting) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *ExceedSpecSetting) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.


### GetIncident

`func (o *ExceedSpecSetting) GetIncident() bool`

GetIncident returns the Incident field if non-nil, zero value otherwise.

### GetIncidentOk

`func (o *ExceedSpecSetting) GetIncidentOk() (*bool, bool)`

GetIncidentOk returns a tuple with the Incident field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncident

`func (o *ExceedSpecSetting) SetIncident(v bool)`

SetIncident sets Incident field to given value.

### HasIncident

`func (o *ExceedSpecSetting) HasIncident() bool`

HasIncident returns a boolean if a field has been set.

### GetWids

`func (o *ExceedSpecSetting) GetWids() bool`

GetWids returns the Wids field if non-nil, zero value otherwise.

### GetWidsOk

`func (o *ExceedSpecSetting) GetWidsOk() (*bool, bool)`

GetWidsOk returns a tuple with the Wids field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWids

`func (o *ExceedSpecSetting) SetWids(v bool)`

SetWids sets Wids field to given value.

### HasWids

`func (o *ExceedSpecSetting) HasWids() bool`

HasWids returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


