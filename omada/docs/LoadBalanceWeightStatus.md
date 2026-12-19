# LoadBalanceWeightStatus

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DefaultVirtualWanWeight** | Pointer to [**[]DefaultVirtualWanLoadBalanceWeight**](DefaultVirtualWanLoadBalanceWeight.md) | default virtual wan load balance weight | [optional] 
**DefaultWanWeight** | Pointer to [**[]DefaultLoadBalanceWeight**](DefaultLoadBalanceWeight.md) | default wan load balance weight | [optional] 
**Modified** | Pointer to **bool** | weight of load balance modified or not | [optional] 

## Methods

### NewLoadBalanceWeightStatus

`func NewLoadBalanceWeightStatus() *LoadBalanceWeightStatus`

NewLoadBalanceWeightStatus instantiates a new LoadBalanceWeightStatus object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLoadBalanceWeightStatusWithDefaults

`func NewLoadBalanceWeightStatusWithDefaults() *LoadBalanceWeightStatus`

NewLoadBalanceWeightStatusWithDefaults instantiates a new LoadBalanceWeightStatus object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDefaultVirtualWanWeight

`func (o *LoadBalanceWeightStatus) GetDefaultVirtualWanWeight() []DefaultVirtualWanLoadBalanceWeight`

GetDefaultVirtualWanWeight returns the DefaultVirtualWanWeight field if non-nil, zero value otherwise.

### GetDefaultVirtualWanWeightOk

`func (o *LoadBalanceWeightStatus) GetDefaultVirtualWanWeightOk() (*[]DefaultVirtualWanLoadBalanceWeight, bool)`

GetDefaultVirtualWanWeightOk returns a tuple with the DefaultVirtualWanWeight field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultVirtualWanWeight

`func (o *LoadBalanceWeightStatus) SetDefaultVirtualWanWeight(v []DefaultVirtualWanLoadBalanceWeight)`

SetDefaultVirtualWanWeight sets DefaultVirtualWanWeight field to given value.

### HasDefaultVirtualWanWeight

`func (o *LoadBalanceWeightStatus) HasDefaultVirtualWanWeight() bool`

HasDefaultVirtualWanWeight returns a boolean if a field has been set.

### GetDefaultWanWeight

`func (o *LoadBalanceWeightStatus) GetDefaultWanWeight() []DefaultLoadBalanceWeight`

GetDefaultWanWeight returns the DefaultWanWeight field if non-nil, zero value otherwise.

### GetDefaultWanWeightOk

`func (o *LoadBalanceWeightStatus) GetDefaultWanWeightOk() (*[]DefaultLoadBalanceWeight, bool)`

GetDefaultWanWeightOk returns a tuple with the DefaultWanWeight field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultWanWeight

`func (o *LoadBalanceWeightStatus) SetDefaultWanWeight(v []DefaultLoadBalanceWeight)`

SetDefaultWanWeight sets DefaultWanWeight field to given value.

### HasDefaultWanWeight

`func (o *LoadBalanceWeightStatus) HasDefaultWanWeight() bool`

HasDefaultWanWeight returns a boolean if a field has been set.

### GetModified

`func (o *LoadBalanceWeightStatus) GetModified() bool`

GetModified returns the Modified field if non-nil, zero value otherwise.

### GetModifiedOk

`func (o *LoadBalanceWeightStatus) GetModifiedOk() (*bool, bool)`

GetModifiedOk returns a tuple with the Modified field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModified

`func (o *LoadBalanceWeightStatus) SetModified(v bool)`

SetModified sets Modified field to given value.

### HasModified

`func (o *LoadBalanceWeightStatus) HasModified() bool`

HasModified returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


