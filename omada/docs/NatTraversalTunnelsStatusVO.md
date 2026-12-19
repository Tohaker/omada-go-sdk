# NatTraversalTunnelsStatusVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TunnelsStatus** | Pointer to [**[]NatTraversalSingleTunnelStatusVO**](NatTraversalSingleTunnelStatusVO.md) | Status of the remote access tunnels. 0: Disconnected, 1: Connected, 2: Connecting, -1: Heartbeat Missed, -2: Expired. | [optional] 

## Methods

### NewNatTraversalTunnelsStatusVO

`func NewNatTraversalTunnelsStatusVO() *NatTraversalTunnelsStatusVO`

NewNatTraversalTunnelsStatusVO instantiates a new NatTraversalTunnelsStatusVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNatTraversalTunnelsStatusVOWithDefaults

`func NewNatTraversalTunnelsStatusVOWithDefaults() *NatTraversalTunnelsStatusVO`

NewNatTraversalTunnelsStatusVOWithDefaults instantiates a new NatTraversalTunnelsStatusVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTunnelsStatus

`func (o *NatTraversalTunnelsStatusVO) GetTunnelsStatus() []NatTraversalSingleTunnelStatusVO`

GetTunnelsStatus returns the TunnelsStatus field if non-nil, zero value otherwise.

### GetTunnelsStatusOk

`func (o *NatTraversalTunnelsStatusVO) GetTunnelsStatusOk() (*[]NatTraversalSingleTunnelStatusVO, bool)`

GetTunnelsStatusOk returns a tuple with the TunnelsStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTunnelsStatus

`func (o *NatTraversalTunnelsStatusVO) SetTunnelsStatus(v []NatTraversalSingleTunnelStatusVO)`

SetTunnelsStatus sets TunnelsStatus field to given value.

### HasTunnelsStatus

`func (o *NatTraversalTunnelsStatusVO) HasTunnelsStatus() bool`

HasTunnelsStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


