# ObjectItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Mac** | Pointer to **string** | MAC address to add to or remove from the ignore list. | [optional] 

## Methods

### NewObjectItem

`func NewObjectItem() *ObjectItem`

NewObjectItem instantiates a new ObjectItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewObjectItemWithDefaults

`func NewObjectItemWithDefaults() *ObjectItem`

NewObjectItemWithDefaults instantiates a new ObjectItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMac

`func (o *ObjectItem) GetMac() string`

GetMac returns the Mac field if non-nil, zero value otherwise.

### GetMacOk

`func (o *ObjectItem) GetMacOk() (*string, bool)`

GetMacOk returns a tuple with the Mac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMac

`func (o *ObjectItem) SetMac(v string)`

SetMac sets Mac field to given value.

### HasMac

`func (o *ObjectItem) HasMac() bool`

HasMac returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


