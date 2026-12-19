# FrequencyPointVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Frequency** | Pointer to **int32** | Radio frequency | [optional] 
**Probability** | Pointer to **[]int32** | Probability distribution of RSSI values at the frequency | [optional] 

## Methods

### NewFrequencyPointVO

`func NewFrequencyPointVO() *FrequencyPointVO`

NewFrequencyPointVO instantiates a new FrequencyPointVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFrequencyPointVOWithDefaults

`func NewFrequencyPointVOWithDefaults() *FrequencyPointVO`

NewFrequencyPointVOWithDefaults instantiates a new FrequencyPointVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFrequency

`func (o *FrequencyPointVO) GetFrequency() int32`

GetFrequency returns the Frequency field if non-nil, zero value otherwise.

### GetFrequencyOk

`func (o *FrequencyPointVO) GetFrequencyOk() (*int32, bool)`

GetFrequencyOk returns a tuple with the Frequency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFrequency

`func (o *FrequencyPointVO) SetFrequency(v int32)`

SetFrequency sets Frequency field to given value.

### HasFrequency

`func (o *FrequencyPointVO) HasFrequency() bool`

HasFrequency returns a boolean if a field has been set.

### GetProbability

`func (o *FrequencyPointVO) GetProbability() []int32`

GetProbability returns the Probability field if non-nil, zero value otherwise.

### GetProbabilityOk

`func (o *FrequencyPointVO) GetProbabilityOk() (*[]int32, bool)`

GetProbabilityOk returns a tuple with the Probability field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProbability

`func (o *FrequencyPointVO) SetProbability(v []int32)`

SetProbability sets Probability field to given value.

### HasProbability

`func (o *FrequencyPointVO) HasProbability() bool`

HasProbability returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


