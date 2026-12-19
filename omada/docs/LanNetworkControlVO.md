# LanNetworkControlVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**LanNetworks** | Pointer to [**[]NovaLanNetworkVO**](NovaLanNetworkVO.md) | All Lan Network list. | [optional] 
**Selected** | Pointer to **[]string** | selected lan id list. | [optional] 

## Methods

### NewLanNetworkControlVO

`func NewLanNetworkControlVO() *LanNetworkControlVO`

NewLanNetworkControlVO instantiates a new LanNetworkControlVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLanNetworkControlVOWithDefaults

`func NewLanNetworkControlVOWithDefaults() *LanNetworkControlVO`

NewLanNetworkControlVOWithDefaults instantiates a new LanNetworkControlVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLanNetworks

`func (o *LanNetworkControlVO) GetLanNetworks() []NovaLanNetworkVO`

GetLanNetworks returns the LanNetworks field if non-nil, zero value otherwise.

### GetLanNetworksOk

`func (o *LanNetworkControlVO) GetLanNetworksOk() (*[]NovaLanNetworkVO, bool)`

GetLanNetworksOk returns a tuple with the LanNetworks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanNetworks

`func (o *LanNetworkControlVO) SetLanNetworks(v []NovaLanNetworkVO)`

SetLanNetworks sets LanNetworks field to given value.

### HasLanNetworks

`func (o *LanNetworkControlVO) HasLanNetworks() bool`

HasLanNetworks returns a boolean if a field has been set.

### GetSelected

`func (o *LanNetworkControlVO) GetSelected() []string`

GetSelected returns the Selected field if non-nil, zero value otherwise.

### GetSelectedOk

`func (o *LanNetworkControlVO) GetSelectedOk() (*[]string, bool)`

GetSelectedOk returns a tuple with the Selected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelected

`func (o *LanNetworkControlVO) SetSelected(v []string)`

SetSelected sets Selected field to given value.

### HasSelected

`func (o *LanNetworkControlVO) HasSelected() bool`

HasSelected returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


