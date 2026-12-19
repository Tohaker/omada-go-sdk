# RoamingOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AiRoamingEnable** | **bool** | Whether to enable AI roaming, this configuration will take effect only when fast roaming is enabled. true: AI roaming is enabled; false: AI roaming is disabled. Required. | 
**FastRoamingEnable** | **bool** | Whether to enable fast roaming. true: fast roaming is enabled; false: fast roaming is disabled. Required. | 
**NonStickRoamingEnable** | Pointer to **bool** | Whether to enable non-stick roaming. true: non-stick roaming is enabled; false: non-stick roaming is disabled. | [optional] 

## Methods

### NewRoamingOpenApiVO

`func NewRoamingOpenApiVO(aiRoamingEnable bool, fastRoamingEnable bool, ) *RoamingOpenApiVO`

NewRoamingOpenApiVO instantiates a new RoamingOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRoamingOpenApiVOWithDefaults

`func NewRoamingOpenApiVOWithDefaults() *RoamingOpenApiVO`

NewRoamingOpenApiVOWithDefaults instantiates a new RoamingOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAiRoamingEnable

`func (o *RoamingOpenApiVO) GetAiRoamingEnable() bool`

GetAiRoamingEnable returns the AiRoamingEnable field if non-nil, zero value otherwise.

### GetAiRoamingEnableOk

`func (o *RoamingOpenApiVO) GetAiRoamingEnableOk() (*bool, bool)`

GetAiRoamingEnableOk returns a tuple with the AiRoamingEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAiRoamingEnable

`func (o *RoamingOpenApiVO) SetAiRoamingEnable(v bool)`

SetAiRoamingEnable sets AiRoamingEnable field to given value.


### GetFastRoamingEnable

`func (o *RoamingOpenApiVO) GetFastRoamingEnable() bool`

GetFastRoamingEnable returns the FastRoamingEnable field if non-nil, zero value otherwise.

### GetFastRoamingEnableOk

`func (o *RoamingOpenApiVO) GetFastRoamingEnableOk() (*bool, bool)`

GetFastRoamingEnableOk returns a tuple with the FastRoamingEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFastRoamingEnable

`func (o *RoamingOpenApiVO) SetFastRoamingEnable(v bool)`

SetFastRoamingEnable sets FastRoamingEnable field to given value.


### GetNonStickRoamingEnable

`func (o *RoamingOpenApiVO) GetNonStickRoamingEnable() bool`

GetNonStickRoamingEnable returns the NonStickRoamingEnable field if non-nil, zero value otherwise.

### GetNonStickRoamingEnableOk

`func (o *RoamingOpenApiVO) GetNonStickRoamingEnableOk() (*bool, bool)`

GetNonStickRoamingEnableOk returns a tuple with the NonStickRoamingEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNonStickRoamingEnable

`func (o *RoamingOpenApiVO) SetNonStickRoamingEnable(v bool)`

SetNonStickRoamingEnable sets NonStickRoamingEnable field to given value.

### HasNonStickRoamingEnable

`func (o *RoamingOpenApiVO) HasNonStickRoamingEnable() bool`

HasNonStickRoamingEnable returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


