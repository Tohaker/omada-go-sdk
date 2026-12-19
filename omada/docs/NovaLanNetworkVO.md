# NovaLanNetworkVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**GatewaySubnet** | Pointer to **string** | Lan Network subnet | [optional] 
**Id** | Pointer to **string** | Lan Network id. | [optional] 
**Name** | Pointer to **string** | Lan Network name. | [optional] 
**Selected** | Pointer to **bool** | Lan Network is selected or not. | [optional] 

## Methods

### NewNovaLanNetworkVO

`func NewNovaLanNetworkVO() *NovaLanNetworkVO`

NewNovaLanNetworkVO instantiates a new NovaLanNetworkVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNovaLanNetworkVOWithDefaults

`func NewNovaLanNetworkVOWithDefaults() *NovaLanNetworkVO`

NewNovaLanNetworkVOWithDefaults instantiates a new NovaLanNetworkVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGatewaySubnet

`func (o *NovaLanNetworkVO) GetGatewaySubnet() string`

GetGatewaySubnet returns the GatewaySubnet field if non-nil, zero value otherwise.

### GetGatewaySubnetOk

`func (o *NovaLanNetworkVO) GetGatewaySubnetOk() (*string, bool)`

GetGatewaySubnetOk returns a tuple with the GatewaySubnet field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGatewaySubnet

`func (o *NovaLanNetworkVO) SetGatewaySubnet(v string)`

SetGatewaySubnet sets GatewaySubnet field to given value.

### HasGatewaySubnet

`func (o *NovaLanNetworkVO) HasGatewaySubnet() bool`

HasGatewaySubnet returns a boolean if a field has been set.

### GetId

`func (o *NovaLanNetworkVO) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *NovaLanNetworkVO) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *NovaLanNetworkVO) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *NovaLanNetworkVO) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *NovaLanNetworkVO) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *NovaLanNetworkVO) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *NovaLanNetworkVO) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *NovaLanNetworkVO) HasName() bool`

HasName returns a boolean if a field has been set.

### GetSelected

`func (o *NovaLanNetworkVO) GetSelected() bool`

GetSelected returns the Selected field if non-nil, zero value otherwise.

### GetSelectedOk

`func (o *NovaLanNetworkVO) GetSelectedOk() (*bool, bool)`

GetSelectedOk returns a tuple with the Selected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelected

`func (o *NovaLanNetworkVO) SetSelected(v bool)`

SetSelected sets Selected field to given value.

### HasSelected

`func (o *NovaLanNetworkVO) HasSelected() bool`

HasSelected returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


