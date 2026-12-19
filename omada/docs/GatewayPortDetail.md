# GatewayPortDetail

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Duplex** | Pointer to **int32** | Port duplex, 1-”Half”，2-“Full” | [optional] 
**Name** | Pointer to **string** | Port name | [optional] 
**Port** | Pointer to **int32** | Port serial number | [optional] 
**PortCap** | Pointer to [**[]OsgLinkCap**](OsgLinkCap.md) | Port Capability | [optional] 
**Rx** | Pointer to **int64** | Port total rx bytes | [optional] 
**Speed** | Pointer to **int32** | Port speed, 1:10Mbps, 2:100Mbps, 3:1000Mbps, 4:2.5Gbps, 5:10Gbps | [optional] 
**Tx** | Pointer to **int64** | Port total tx bytes | [optional] 

## Methods

### NewGatewayPortDetail

`func NewGatewayPortDetail() *GatewayPortDetail`

NewGatewayPortDetail instantiates a new GatewayPortDetail object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGatewayPortDetailWithDefaults

`func NewGatewayPortDetailWithDefaults() *GatewayPortDetail`

NewGatewayPortDetailWithDefaults instantiates a new GatewayPortDetail object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDuplex

`func (o *GatewayPortDetail) GetDuplex() int32`

GetDuplex returns the Duplex field if non-nil, zero value otherwise.

### GetDuplexOk

`func (o *GatewayPortDetail) GetDuplexOk() (*int32, bool)`

GetDuplexOk returns a tuple with the Duplex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuplex

`func (o *GatewayPortDetail) SetDuplex(v int32)`

SetDuplex sets Duplex field to given value.

### HasDuplex

`func (o *GatewayPortDetail) HasDuplex() bool`

HasDuplex returns a boolean if a field has been set.

### GetName

`func (o *GatewayPortDetail) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *GatewayPortDetail) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *GatewayPortDetail) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *GatewayPortDetail) HasName() bool`

HasName returns a boolean if a field has been set.

### GetPort

`func (o *GatewayPortDetail) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *GatewayPortDetail) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *GatewayPortDetail) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *GatewayPortDetail) HasPort() bool`

HasPort returns a boolean if a field has been set.

### GetPortCap

`func (o *GatewayPortDetail) GetPortCap() []OsgLinkCap`

GetPortCap returns the PortCap field if non-nil, zero value otherwise.

### GetPortCapOk

`func (o *GatewayPortDetail) GetPortCapOk() (*[]OsgLinkCap, bool)`

GetPortCapOk returns a tuple with the PortCap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPortCap

`func (o *GatewayPortDetail) SetPortCap(v []OsgLinkCap)`

SetPortCap sets PortCap field to given value.

### HasPortCap

`func (o *GatewayPortDetail) HasPortCap() bool`

HasPortCap returns a boolean if a field has been set.

### GetRx

`func (o *GatewayPortDetail) GetRx() int64`

GetRx returns the Rx field if non-nil, zero value otherwise.

### GetRxOk

`func (o *GatewayPortDetail) GetRxOk() (*int64, bool)`

GetRxOk returns a tuple with the Rx field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRx

`func (o *GatewayPortDetail) SetRx(v int64)`

SetRx sets Rx field to given value.

### HasRx

`func (o *GatewayPortDetail) HasRx() bool`

HasRx returns a boolean if a field has been set.

### GetSpeed

`func (o *GatewayPortDetail) GetSpeed() int32`

GetSpeed returns the Speed field if non-nil, zero value otherwise.

### GetSpeedOk

`func (o *GatewayPortDetail) GetSpeedOk() (*int32, bool)`

GetSpeedOk returns a tuple with the Speed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSpeed

`func (o *GatewayPortDetail) SetSpeed(v int32)`

SetSpeed sets Speed field to given value.

### HasSpeed

`func (o *GatewayPortDetail) HasSpeed() bool`

HasSpeed returns a boolean if a field has been set.

### GetTx

`func (o *GatewayPortDetail) GetTx() int64`

GetTx returns the Tx field if non-nil, zero value otherwise.

### GetTxOk

`func (o *GatewayPortDetail) GetTxOk() (*int64, bool)`

GetTxOk returns a tuple with the Tx field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTx

`func (o *GatewayPortDetail) SetTx(v int64)`

SetTx sets Tx field to given value.

### HasTx

`func (o *GatewayPortDetail) HasTx() bool`

HasTx returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


