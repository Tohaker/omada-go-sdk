# ClientActivitiesVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ActiveEapClientNum** | Pointer to **int32** | Number of EAP clients online at the statistics time. | [optional] 
**ActiveSwitchClientNum** | Pointer to **int32** | Number of switch clients online at the statistics time. | [optional] 
**DisconnectEapClientNum** | Pointer to **int32** | Number of EAP clients disconnected during the statistics interval. | [optional] 
**DisconnectSwitchClientNum** | Pointer to **int32** | Number of switch clients disconnected during the statistics interval. | [optional] 
**NewEapClientNum** | Pointer to **int32** | Number of newly online EAP clients during the statistics interval. | [optional] 
**NewSwitchClientNum** | Pointer to **int32** | Number of newly online switch clients during the statistics interval. | [optional] 
**Time** | Pointer to **int64** | Timestamp of the statistics data, in seconds. | [optional] 

## Methods

### NewClientActivitiesVO

`func NewClientActivitiesVO() *ClientActivitiesVO`

NewClientActivitiesVO instantiates a new ClientActivitiesVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientActivitiesVOWithDefaults

`func NewClientActivitiesVOWithDefaults() *ClientActivitiesVO`

NewClientActivitiesVOWithDefaults instantiates a new ClientActivitiesVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetActiveEapClientNum

`func (o *ClientActivitiesVO) GetActiveEapClientNum() int32`

GetActiveEapClientNum returns the ActiveEapClientNum field if non-nil, zero value otherwise.

### GetActiveEapClientNumOk

`func (o *ClientActivitiesVO) GetActiveEapClientNumOk() (*int32, bool)`

GetActiveEapClientNumOk returns a tuple with the ActiveEapClientNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActiveEapClientNum

`func (o *ClientActivitiesVO) SetActiveEapClientNum(v int32)`

SetActiveEapClientNum sets ActiveEapClientNum field to given value.

### HasActiveEapClientNum

`func (o *ClientActivitiesVO) HasActiveEapClientNum() bool`

HasActiveEapClientNum returns a boolean if a field has been set.

### GetActiveSwitchClientNum

`func (o *ClientActivitiesVO) GetActiveSwitchClientNum() int32`

GetActiveSwitchClientNum returns the ActiveSwitchClientNum field if non-nil, zero value otherwise.

### GetActiveSwitchClientNumOk

`func (o *ClientActivitiesVO) GetActiveSwitchClientNumOk() (*int32, bool)`

GetActiveSwitchClientNumOk returns a tuple with the ActiveSwitchClientNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActiveSwitchClientNum

`func (o *ClientActivitiesVO) SetActiveSwitchClientNum(v int32)`

SetActiveSwitchClientNum sets ActiveSwitchClientNum field to given value.

### HasActiveSwitchClientNum

`func (o *ClientActivitiesVO) HasActiveSwitchClientNum() bool`

HasActiveSwitchClientNum returns a boolean if a field has been set.

### GetDisconnectEapClientNum

`func (o *ClientActivitiesVO) GetDisconnectEapClientNum() int32`

GetDisconnectEapClientNum returns the DisconnectEapClientNum field if non-nil, zero value otherwise.

### GetDisconnectEapClientNumOk

`func (o *ClientActivitiesVO) GetDisconnectEapClientNumOk() (*int32, bool)`

GetDisconnectEapClientNumOk returns a tuple with the DisconnectEapClientNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisconnectEapClientNum

`func (o *ClientActivitiesVO) SetDisconnectEapClientNum(v int32)`

SetDisconnectEapClientNum sets DisconnectEapClientNum field to given value.

### HasDisconnectEapClientNum

`func (o *ClientActivitiesVO) HasDisconnectEapClientNum() bool`

HasDisconnectEapClientNum returns a boolean if a field has been set.

### GetDisconnectSwitchClientNum

`func (o *ClientActivitiesVO) GetDisconnectSwitchClientNum() int32`

GetDisconnectSwitchClientNum returns the DisconnectSwitchClientNum field if non-nil, zero value otherwise.

### GetDisconnectSwitchClientNumOk

`func (o *ClientActivitiesVO) GetDisconnectSwitchClientNumOk() (*int32, bool)`

GetDisconnectSwitchClientNumOk returns a tuple with the DisconnectSwitchClientNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisconnectSwitchClientNum

`func (o *ClientActivitiesVO) SetDisconnectSwitchClientNum(v int32)`

SetDisconnectSwitchClientNum sets DisconnectSwitchClientNum field to given value.

### HasDisconnectSwitchClientNum

`func (o *ClientActivitiesVO) HasDisconnectSwitchClientNum() bool`

HasDisconnectSwitchClientNum returns a boolean if a field has been set.

### GetNewEapClientNum

`func (o *ClientActivitiesVO) GetNewEapClientNum() int32`

GetNewEapClientNum returns the NewEapClientNum field if non-nil, zero value otherwise.

### GetNewEapClientNumOk

`func (o *ClientActivitiesVO) GetNewEapClientNumOk() (*int32, bool)`

GetNewEapClientNumOk returns a tuple with the NewEapClientNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewEapClientNum

`func (o *ClientActivitiesVO) SetNewEapClientNum(v int32)`

SetNewEapClientNum sets NewEapClientNum field to given value.

### HasNewEapClientNum

`func (o *ClientActivitiesVO) HasNewEapClientNum() bool`

HasNewEapClientNum returns a boolean if a field has been set.

### GetNewSwitchClientNum

`func (o *ClientActivitiesVO) GetNewSwitchClientNum() int32`

GetNewSwitchClientNum returns the NewSwitchClientNum field if non-nil, zero value otherwise.

### GetNewSwitchClientNumOk

`func (o *ClientActivitiesVO) GetNewSwitchClientNumOk() (*int32, bool)`

GetNewSwitchClientNumOk returns a tuple with the NewSwitchClientNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewSwitchClientNum

`func (o *ClientActivitiesVO) SetNewSwitchClientNum(v int32)`

SetNewSwitchClientNum sets NewSwitchClientNum field to given value.

### HasNewSwitchClientNum

`func (o *ClientActivitiesVO) HasNewSwitchClientNum() bool`

HasNewSwitchClientNum returns a boolean if a field has been set.

### GetTime

`func (o *ClientActivitiesVO) GetTime() int64`

GetTime returns the Time field if non-nil, zero value otherwise.

### GetTimeOk

`func (o *ClientActivitiesVO) GetTimeOk() (*int64, bool)`

GetTimeOk returns a tuple with the Time field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTime

`func (o *ClientActivitiesVO) SetTime(v int64)`

SetTime sets Time field to given value.

### HasTime

`func (o *ClientActivitiesVO) HasTime() bool`

HasTime returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


