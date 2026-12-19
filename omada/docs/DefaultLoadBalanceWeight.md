# DefaultLoadBalanceWeight

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PortUuid** | Pointer to **string** | port uuid | [optional] 
**Weight** | Pointer to **int32** | default load balance weight for this port | [optional] 

## Methods

### NewDefaultLoadBalanceWeight

`func NewDefaultLoadBalanceWeight() *DefaultLoadBalanceWeight`

NewDefaultLoadBalanceWeight instantiates a new DefaultLoadBalanceWeight object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDefaultLoadBalanceWeightWithDefaults

`func NewDefaultLoadBalanceWeightWithDefaults() *DefaultLoadBalanceWeight`

NewDefaultLoadBalanceWeightWithDefaults instantiates a new DefaultLoadBalanceWeight object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPortUuid

`func (o *DefaultLoadBalanceWeight) GetPortUuid() string`

GetPortUuid returns the PortUuid field if non-nil, zero value otherwise.

### GetPortUuidOk

`func (o *DefaultLoadBalanceWeight) GetPortUuidOk() (*string, bool)`

GetPortUuidOk returns a tuple with the PortUuid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortUuid

`func (o *DefaultLoadBalanceWeight) SetPortUuid(v string)`

SetPortUuid sets PortUuid field to given value.

### HasPortUuid

`func (o *DefaultLoadBalanceWeight) HasPortUuid() bool`

HasPortUuid returns a boolean if a field has been set.

### GetWeight

`func (o *DefaultLoadBalanceWeight) GetWeight() int32`

GetWeight returns the Weight field if non-nil, zero value otherwise.

### GetWeightOk

`func (o *DefaultLoadBalanceWeight) GetWeightOk() (*int32, bool)`

GetWeightOk returns a tuple with the Weight field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWeight

`func (o *DefaultLoadBalanceWeight) SetWeight(v int32)`

SetWeight sets Weight field to given value.

### HasWeight

`func (o *DefaultLoadBalanceWeight) HasWeight() bool`

HasWeight returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


