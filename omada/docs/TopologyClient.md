# TopologyClient

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Guest** | Pointer to **bool** | Whether the client is a guest. | [optional] 
**Mac** | Pointer to **string** | Client MAC address, like AA-BB-CC-DD-EE-FF. | [optional] 
**Name** | Pointer to **string** | Client name. | [optional] 
**Type** | Pointer to **string** | Client Type. | [optional] 
**UpApInfo** | Pointer to [**TopologyClientUplinkApInfo**](TopologyClientUplinkApInfo.md) | Uplink Information while Uplink Device is Ap. | [optional] 
**UpGatewayInfo** | Pointer to [**TopologyClientUplinkGatewayInfo**](TopologyClientUplinkGatewayInfo.md) | Uplink Information while Uplink Device is Gateway. | [optional] 
**UpSwitchInfo** | Pointer to [**TopologyClientUplinkSwitchInfo**](TopologyClientUplinkSwitchInfo.md) | Uplink Information while Uplink Device is Switch. | [optional] 
**Wireless** | Pointer to **bool** | Whether the client is wireless. | [optional] 

## Methods

### NewTopologyClient

`func NewTopologyClient() *TopologyClient`

NewTopologyClient instantiates a new TopologyClient object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTopologyClientWithDefaults

`func NewTopologyClientWithDefaults() *TopologyClient`

NewTopologyClientWithDefaults instantiates a new TopologyClient object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGuest

`func (o *TopologyClient) GetGuest() bool`

GetGuest returns the Guest field if non-nil, zero value otherwise.

### GetGuestOk

`func (o *TopologyClient) GetGuestOk() (*bool, bool)`

GetGuestOk returns a tuple with the Guest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGuest

`func (o *TopologyClient) SetGuest(v bool)`

SetGuest sets Guest field to given value.

### HasGuest

`func (o *TopologyClient) HasGuest() bool`

HasGuest returns a boolean if a field has been set.

### GetMac

`func (o *TopologyClient) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *TopologyClient) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *TopologyClient) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *TopologyClient) HasMac() bool`

HasMac returns a boolean if a field has been set.

### GetName

`func (o *TopologyClient) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *TopologyClient) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *TopologyClient) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *TopologyClient) HasName() bool`

HasName returns a boolean if a field has been set.

### GetType

`func (o *TopologyClient) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *TopologyClient) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *TopologyClient) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *TopologyClient) HasType() bool`

HasType returns a boolean if a field has been set.

### GetUpApInfo

`func (o *TopologyClient) GetUpApInfo() TopologyClientUplinkApInfo`

GetUpApInfo returns the UpApInfo field if non-nil, zero value otherwise.

### GetUpApInfoOk

`func (o *TopologyClient) GetUpApInfoOk() (*TopologyClientUplinkApInfo, bool)`

GetUpApInfoOk returns a tuple with the UpApInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpApInfo

`func (o *TopologyClient) SetUpApInfo(v TopologyClientUplinkApInfo)`

SetUpApInfo sets UpApInfo field to given value.

### HasUpApInfo

`func (o *TopologyClient) HasUpApInfo() bool`

HasUpApInfo returns a boolean if a field has been set.

### GetUpGatewayInfo

`func (o *TopologyClient) GetUpGatewayInfo() TopologyClientUplinkGatewayInfo`

GetUpGatewayInfo returns the UpGatewayInfo field if non-nil, zero value otherwise.

### GetUpGatewayInfoOk

`func (o *TopologyClient) GetUpGatewayInfoOk() (*TopologyClientUplinkGatewayInfo, bool)`

GetUpGatewayInfoOk returns a tuple with the UpGatewayInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpGatewayInfo

`func (o *TopologyClient) SetUpGatewayInfo(v TopologyClientUplinkGatewayInfo)`

SetUpGatewayInfo sets UpGatewayInfo field to given value.

### HasUpGatewayInfo

`func (o *TopologyClient) HasUpGatewayInfo() bool`

HasUpGatewayInfo returns a boolean if a field has been set.

### GetUpSwitchInfo

`func (o *TopologyClient) GetUpSwitchInfo() TopologyClientUplinkSwitchInfo`

GetUpSwitchInfo returns the UpSwitchInfo field if non-nil, zero value otherwise.

### GetUpSwitchInfoOk

`func (o *TopologyClient) GetUpSwitchInfoOk() (*TopologyClientUplinkSwitchInfo, bool)`

GetUpSwitchInfoOk returns a tuple with the UpSwitchInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpSwitchInfo

`func (o *TopologyClient) SetUpSwitchInfo(v TopologyClientUplinkSwitchInfo)`

SetUpSwitchInfo sets UpSwitchInfo field to given value.

### HasUpSwitchInfo

`func (o *TopologyClient) HasUpSwitchInfo() bool`

HasUpSwitchInfo returns a boolean if a field has been set.

### GetWireless

`func (o *TopologyClient) GetWireless() bool`

GetWireless returns the Wireless field if non-nil, zero value otherwise.

### GetWirelessOk

`func (o *TopologyClient) GetWirelessOk() (*bool, bool)`

GetWirelessOk returns a tuple with the Wireless field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWireless

`func (o *TopologyClient) SetWireless(v bool)`

SetWireless sets Wireless field to given value.

### HasWireless

`func (o *TopologyClient) HasWireless() bool`

HasWireless returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


