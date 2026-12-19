# ApPortPoeSettingOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PoeInputMode** | Pointer to **int32** | AP PoE input mode. 0: OFF; 1: BT; 2: AT; 3: AF. | [optional] 
**PoeOutEnable** | Pointer to **bool** | Whether PoE output is enabled. | [optional] 
**PoeState** | Pointer to **int32** | Current PoE output state. 0: powering; 1: not powering. | [optional] 
**SupportPoe** | Pointer to **bool** | Whether the port supports PoE output. | [optional] 

## Methods

### NewApPortPoeSettingOpenApiVO

`func NewApPortPoeSettingOpenApiVO() *ApPortPoeSettingOpenApiVO`

NewApPortPoeSettingOpenApiVO instantiates a new ApPortPoeSettingOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApPortPoeSettingOpenApiVOWithDefaults

`func NewApPortPoeSettingOpenApiVOWithDefaults() *ApPortPoeSettingOpenApiVO`

NewApPortPoeSettingOpenApiVOWithDefaults instantiates a new ApPortPoeSettingOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPoeInputMode

`func (o *ApPortPoeSettingOpenApiVO) GetPoeInputMode() int32`

GetPoeInputMode returns the PoeInputMode field if non-nil, zero value otherwise.

### GetPoeInputModeOk

`func (o *ApPortPoeSettingOpenApiVO) GetPoeInputModeOk() (*int32, bool)`

GetPoeInputModeOk returns a tuple with the PoeInputMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoeInputMode

`func (o *ApPortPoeSettingOpenApiVO) SetPoeInputMode(v int32)`

SetPoeInputMode sets PoeInputMode field to given value.

### HasPoeInputMode

`func (o *ApPortPoeSettingOpenApiVO) HasPoeInputMode() bool`

HasPoeInputMode returns a boolean if a field has been set.

### GetPoeOutEnable

`func (o *ApPortPoeSettingOpenApiVO) GetPoeOutEnable() bool`

GetPoeOutEnable returns the PoeOutEnable field if non-nil, zero value otherwise.

### GetPoeOutEnableOk

`func (o *ApPortPoeSettingOpenApiVO) GetPoeOutEnableOk() (*bool, bool)`

GetPoeOutEnableOk returns a tuple with the PoeOutEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoeOutEnable

`func (o *ApPortPoeSettingOpenApiVO) SetPoeOutEnable(v bool)`

SetPoeOutEnable sets PoeOutEnable field to given value.

### HasPoeOutEnable

`func (o *ApPortPoeSettingOpenApiVO) HasPoeOutEnable() bool`

HasPoeOutEnable returns a boolean if a field has been set.

### GetPoeState

`func (o *ApPortPoeSettingOpenApiVO) GetPoeState() int32`

GetPoeState returns the PoeState field if non-nil, zero value otherwise.

### GetPoeStateOk

`func (o *ApPortPoeSettingOpenApiVO) GetPoeStateOk() (*int32, bool)`

GetPoeStateOk returns a tuple with the PoeState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoeState

`func (o *ApPortPoeSettingOpenApiVO) SetPoeState(v int32)`

SetPoeState sets PoeState field to given value.

### HasPoeState

`func (o *ApPortPoeSettingOpenApiVO) HasPoeState() bool`

HasPoeState returns a boolean if a field has been set.

### GetSupportPoe

`func (o *ApPortPoeSettingOpenApiVO) GetSupportPoe() bool`

GetSupportPoe returns the SupportPoe field if non-nil, zero value otherwise.

### GetSupportPoeOk

`func (o *ApPortPoeSettingOpenApiVO) GetSupportPoeOk() (*bool, bool)`

GetSupportPoeOk returns a tuple with the SupportPoe field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportPoe

`func (o *ApPortPoeSettingOpenApiVO) SetSupportPoe(v bool)`

SetSupportPoe sets SupportPoe field to given value.

### HasSupportPoe

`func (o *ApPortPoeSettingOpenApiVO) HasSupportPoe() bool`

HasSupportPoe returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


