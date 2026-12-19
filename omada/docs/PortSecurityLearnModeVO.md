# PortSecurityLearnModeVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MacLearningEnable** | Pointer to **int32** | Port Security based on mac learning limit parameter [MacLearningEnable] should between 0 and 1. | [optional] 
**MacLearningLimit** | Pointer to **int32** | Port Security based on mac learning limit parameter [macLearningLimit] should between 0 and 64. Required when macLearningEnable is 1 (enabled). | [optional] 
**MacLearningMode** | Pointer to **int32** | Port Security based on mac learning limit parameter [MacLearningMode] should between 0 and 3. 0: delete on timeout, 1:delete on reboot, 2:permanent, 3:sticky. | [optional] 

## Methods

### NewPortSecurityLearnModeVO

`func NewPortSecurityLearnModeVO() *PortSecurityLearnModeVO`

NewPortSecurityLearnModeVO instantiates a new PortSecurityLearnModeVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPortSecurityLearnModeVOWithDefaults

`func NewPortSecurityLearnModeVOWithDefaults() *PortSecurityLearnModeVO`

NewPortSecurityLearnModeVOWithDefaults instantiates a new PortSecurityLearnModeVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMacLearningEnable

`func (o *PortSecurityLearnModeVO) GetMacLearningEnable() int32`

GetMacLearningEnable returns the MacLearningEnable field if non-nil, zero value otherwise.

### GetMacLearningEnableOk

`func (o *PortSecurityLearnModeVO) GetMacLearningEnableOk() (*int32, bool)`

GetMacLearningEnableOk returns a tuple with the MacLearningEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMacLearningEnable

`func (o *PortSecurityLearnModeVO) SetMacLearningEnable(v int32)`

SetMacLearningEnable sets MacLearningEnable field to given value.

### HasMacLearningEnable

`func (o *PortSecurityLearnModeVO) HasMacLearningEnable() bool`

HasMacLearningEnable returns a boolean if a field has been set.

### GetMacLearningLimit

`func (o *PortSecurityLearnModeVO) GetMacLearningLimit() int32`

GetMacLearningLimit returns the MacLearningLimit field if non-nil, zero value otherwise.

### GetMacLearningLimitOk

`func (o *PortSecurityLearnModeVO) GetMacLearningLimitOk() (*int32, bool)`

GetMacLearningLimitOk returns a tuple with the MacLearningLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMacLearningLimit

`func (o *PortSecurityLearnModeVO) SetMacLearningLimit(v int32)`

SetMacLearningLimit sets MacLearningLimit field to given value.

### HasMacLearningLimit

`func (o *PortSecurityLearnModeVO) HasMacLearningLimit() bool`

HasMacLearningLimit returns a boolean if a field has been set.

### GetMacLearningMode

`func (o *PortSecurityLearnModeVO) GetMacLearningMode() int32`

GetMacLearningMode returns the MacLearningMode field if non-nil, zero value otherwise.

### GetMacLearningModeOk

`func (o *PortSecurityLearnModeVO) GetMacLearningModeOk() (*int32, bool)`

GetMacLearningModeOk returns a tuple with the MacLearningMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMacLearningMode

`func (o *PortSecurityLearnModeVO) SetMacLearningMode(v int32)`

SetMacLearningMode sets MacLearningMode field to given value.

### HasMacLearningMode

`func (o *PortSecurityLearnModeVO) HasMacLearningMode() bool`

HasMacLearningMode returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


