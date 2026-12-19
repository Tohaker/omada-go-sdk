# TopologyDiscoveryStatus

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | Pointer to **int32** | Whether topology discovery is currently calculating. 0: not calculating, 1: calculating | [optional] 

## Methods

### NewTopologyDiscoveryStatus

`func NewTopologyDiscoveryStatus() *TopologyDiscoveryStatus`

NewTopologyDiscoveryStatus instantiates a new TopologyDiscoveryStatus object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTopologyDiscoveryStatusWithDefaults

`func NewTopologyDiscoveryStatusWithDefaults() *TopologyDiscoveryStatus`

NewTopologyDiscoveryStatusWithDefaults instantiates a new TopologyDiscoveryStatus object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatus

`func (o *TopologyDiscoveryStatus) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *TopologyDiscoveryStatus) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *TopologyDiscoveryStatus) SetStatus(v int32)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *TopologyDiscoveryStatus) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


